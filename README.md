# La Vallée Perdue

Jeu de ferme et d'aventure en pixel art, jouable dans le navigateur, avec un serveur autoritaire.
Le concept complet (univers, systèmes, roadmap) est dans le document de concept du projet.

Ce dépôt contient les **phases 0 à 4 du MVP** : une vallée en tuiles de 16 px où l'on se
déplace case par case, coupe, mine et fauche avec ses outils, laboure, sème, arrose et récolte,
au rythme d'un cycle jour/nuit, et où dormir sauvegarde la partie dans PostgreSQL. Depuis la
phase 2, on y construit (atelier, puits, séchoir, épouvantail, clôtures), on agrandit le domaine
en dessouchant, et on se bat **au pas** contre les créatures de la lisière et la vague nocturne
qui vise les champs. Depuis la phase 3, chaque activité donne de l'expérience, chaque niveau un point
à placer dans la **Constellation des Racines**, et l'on apprivoise trois créatures de la forêt.
Depuis la phase 4, trois **villageois** s'installent à mesure que le domaine grandit ; on se lie
d'amitié avec eux, et l'amitié peut devenir une romance, puis un mariage.
Le serveur valide chaque action.

## Lancer le jeu en local

Il faut Go 1.24+, Node 22+ et, pour garder la vallée entre deux lancements, PostgreSQL 14+.

```sh
# 0. Une base vide (les tables sont créées au démarrage)
createdb lostvalley

# 1. Le serveur de jeu (port 8080)
cd server
go run ./cmd/lostvalley -db postgres://localhost/lostvalley
# ou LV_DATABASE_URL=postgres://… go run ./cmd/lostvalley

# 2. Le client, dans un autre terminal (port 5173, /ws est relayé vers le serveur)
cd client
npm install
npm run dev
```

Ouvre http://localhost:5173. Deux onglets du même navigateur pilotent **le même personnage**
(critère de sortie de la phase 0). Pour un deuxième joueur, ouvre une fenêtre privée ou ajoute
`?joueur=un-autre-nom` à l'adresse.

Sans `-db`, le serveur tourne en mémoire et prévient que rien ne sera gardé.

Commandes : flèches, ZQSD ou WASD pour se déplacer (une pression brève tourne le personnage sur
place, maintenir fait marcher) ; E maintenu avec une direction fait avancer en travaillant (agir sur
la case devant, avancer, recommencer) ; un clic sur une case voisine s'y tourne et agit, plus loin il
y marche. 1 à 9, la molette ou un clic choisissent l'objet en main ; Espace ou E l'utilise sur la case
en face (l'action s'affiche au-dessus de la barre, et on peut aussi la presser). Face à une culture
mûre, E récolte quel que soit l'objet en main ; face au lit, E va dormir ; face au coffre, E l'ouvre ;
face à un villageois, E lui parle (ou lui offre l'objet en main s'il vient du sac). Au pas, X passe son
tour. Maj + 1 à 5 appelle ou rappelle une créature.

Tous les menus sont dans le **carnet** (Tab, ou le bouton en haut à droite), une page par onglet :
sac (I), construire (B), talents (T), villageois (R) et aide (H). Échap le ferme. La **barre** a
neuf cases : les outils, puis les derniers objets utiles. Un objet garde sa touche tant qu'il en
reste ; un clic dans le sac le prend en main. Au doigt : toucher une case pour y marcher, une case
voisine ou l'action affichée pour agir.

## Déployer (Docker Compose, Coolify)

Le `Dockerfile` à la racine construit **une seule image** : le client compilé est servi par le
serveur Go, sur le même port que `/ws` (port 80 dans le conteneur, 8080 en développement). Le
WebSocket est donc sur la même origine que la page, sans réglage. `docker-compose.yml` y ajoute
PostgreSQL 16, dont les données (toutes les vallées) sont dans le volume persistant
`lostvalley-db`. Aucun port n'est publié sur l'hôte.

**Sur Coolify**

1. Nouvelle ressource → dépôt GitHub `lostValley`, branche `main`, build pack **Docker Compose**,
   fichier `/docker-compose.yml`.
2. Variables d'environnement : renseigner au minimum `POSTGRES_PASSWORD` (lettres et chiffres
   seulement, il est repris tel quel dans l'URL de connexion).
3. Domaine : Coolify en génère un pour le service `lostvalley` (variable
   `SERVICE_FQDN_LOSTVALLEY`). Pour le tien, saisis-le dans le champ *Domains* du service
   **sans port** : `https://vallee.exemple.fr`. Le serveur écoute sur le port 80 du conteneur,
   celui que le proxy de Coolify vise par défaut, donc rien ne se perd si Coolify retire un
   `:port` au redéploiement. Le proxy s'occupe du TLS et relaie le WebSocket (`wss://…/ws`)
   sans configuration. Si un ancien domaine porte encore `:8080`, retire ce suffixe.
4. Déployer. Le service est sain quand `/healthz` répond ; il attend que PostgreSQL le soit.

Un redéploiement arrête le serveur proprement (SIGTERM, 30 s de grâce) : la vallée est
sauvegardée avant l'arrêt. Pense à sauvegarder le volume `lostvalley-db` (ou à activer les
sauvegardes planifiées de Coolify sur la base).

**Variables**

| Variable | Défaut | Rôle |
| --- | --- | --- |
| `POSTGRES_PASSWORD` | *(requis)* | Mot de passe de la base |
| `POSTGRES_USER` | `vallee` | Utilisateur de la base |
| `POSTGRES_DB` | `lostvalley` | Nom de la base |
| `LV_ORIGINS` | `localhost:*,127.0.0.1:*` | Origines **en plus** du domaine du jeu autorisées à ouvrir `/ws` |
| `LV_DEBUG` | `false` | Journaux détaillés |

Le serveur lit aussi `LV_ADDR`, `LV_MAP`, `LV_CONTENT`, `LV_STATIC` et `LV_DATABASE_URL` (équivalents
des options `-addr`, `-map`, `-content`, `-static`, `-db`) ; l'image et le compose les fixent déjà.

**Ailleurs, avec Docker Compose seul**

```sh
cp .env.example .env        # puis choisir POSTGRES_PASSWORD
docker compose up -d --build
```

Le compose ne publie pas de port : place-le derrière ton reverse proxy (qui doit relayer les
en-têtes `Upgrade`/`Connection` pour `/ws`), ou ajoute `ports: ["8080:80"]` au service
`lostvalley` pour un essai en local.

## Ce qu'on peut faire (phase 1)

- **Outils** (gardés à la mort) : houe pour labourer l'herbe, arrosoir (20 charges, se remplit
  face à la rivière), faux pour les herbes hautes, la friche et les cultures fanées, hache pour
  les arbres, pioche pour les rochers. Chaque coup coûte de l'énergie.
- **Cultures** : navet, blé et fève. Une culture arrosée gagne un jour de croissance chaque matin ;
  la pluie (20 % des jours) arrose tout.
- **Le temps passe hors ligne** : une journée dure 18 minutes en jeu, et 1 heure réelle quand la
  vallée est vide. Au retour, le serveur rattrape les jours écoulés d'un coup.
- **Abandon** : 3 jours sans eau et une culture fane ; une terre labourée laissée vide 4 jours
  part en friche ; une culture fanée ou mûre laissée en terre lâche ses graines, et certaines
  **mutent** en variante sauvage rare (navet-lune, blé d'ambre, fève-ronce) qui pousse sans eau.
- **Jour et nuit** : la nuit tombe de 18 h à 21 h. Si tout le monde dans la vallée est au lit, on
  passe au matin. Encore debout à 2 h, on s'effondre et on se réveille à la maison avec la moitié
  de son énergie.
- **Sauvegarde** : chaque matin, quand le dernier joueur part, toutes les minutes si quelque chose
  a changé, et à l'arrêt du serveur.

## Ce qu'on peut faire (phase 2)

- **Construire** (B) : l'**atelier** (2×2) débloque les autres plans : **puits** (remplit
  l'arrosoir), **séchoir** (2×1 : 6 récoltes deviennent des rations en une nuit), **épouvantail**
  (les corbeaux restent à 3 cases) et **clôtures** (arrêtent les bêtes qui marchent ; les
  rongeurs passent dessous, les corbeaux dessus, et une bête bloquée finit par les casser).
  Un bâtiment se pose sur la case en face, en terrain libre et **dans le domaine** ; les
  matériaux sortent du sac, et « Démonter » les rend.
- **Agrandir le domaine** : il commence en 12 × 12 cases autour de la maison (bordure dorée
  en mode construction). Une souche arrachée à la pioche ne repousse plus, et si elle touche
  le domaine, il s'étend de 2 cases autour d'elle.
- **Combat au pas** : dès qu'une créature est à 5 cases, le monde n'avance que quand tu joues.
  Un pas coûte 1 tick, la houe 1, la faux et la pioche 2, la hache 3 ; chaque créature agit
  selon sa vitesse. Avant de frapper, elle marque en rouge les cases visées : tu as un tour
  pour t'écarter ou la frapper. À deux joueurs au pas, celui qui tarde plus de 10 s passe son tour.
- **Quatre créatures de lisière**, chacune défaite par un outil : le **rongeur-racine** vit
  sous terre et seule la houe l'atteint ; le **corbeau voleur** vole par-dessus tout et craint
  la faux (arc de 3 cases) ; le **ronceau** a une écorce que la hache brise pour de bon (et le
  repousse) ; le **scarabée-galet** a une carapace que la pioche perce (et l'étourdit).
- **Vague nocturne** : à 20 h, s'il y a des cultures et quelqu'un d'éveillé, des nuisibles
  sortent de la forêt et mangent les cultures. Plus il y a de champs et de jours, plus ils sont
  nombreux ; les ronceaux et scarabées s'y joignent à partir du jour 3. À l'aube, ils fuient.
  Une vallée vide n'est jamais attaquée.
- **Vie et mort** : 10 points de vie, rendus chaque matin ; manger une récolte ou une ration
  soigne. Tomber à 0 renvoie au lit, et **le sac et tout son contenu sont perdus** ; les outils
  et le **coffre de la maison** sont à l'abri. Quitter le jeu avec une créature à 2 cases ou
  moins compte comme tomber.

## Ce qu'on peut faire (phase 3)

- **Expérience et niveaux** : récolter, labourer, semer, arroser, couper, dessoucher, construire,
  combattre, nourrir et apprivoiser donnent de l'expérience. Chaque niveau donne un point de talent.
- **Constellation des Racines** (T) : 245 nœuds en huit branches autour du cœur, **Terre** (cultures),
  **Foyer** (cuisine), **Sylve** (créatures), **Brume** (exploration, ruse), **Lame** (combat),
  **Veillée** (villageois), **Forge** (matériaux, énergie) et **Cueillette** (plantes sauvages),
  reliées entre elles. Un point prend un nœud relié à ce qu'on a déjà ; le niveau 100 donne 99 points,
  soit deux nœuds sur cinq : il faut choisir. Retirer un point coûte une **graine d'oubli** (une au
  départ, rarement trouvée en fauchant, et le pavot d'oubli en donne).
- **Pierres angulaires** : dix nœuds qui changent une règle, avec leur contrepartie. **Main verte**
  (tes semis se passent d'eau, l'arrosoir n'arrose plus), **Jardin sauvage** (variantes sauvages
  doublées, cultures ordinaires sans surplus), **Grand festin** (bonus du plat doublé, le cru ne rend
  plus que 1 PV), **Meneur de meute** (créatures trois fois plus fortes, tes outils ne blessent plus),
  **Âmes liées** (créatures plus endurantes, plus de production), **Enfant de la brume** (invisible
  dans la brume, vu de plus loin ailleurs), **Lame de verre** (dégâts doublés, vie divisée par deux),
  **Cœur sur la main** (cadeaux doublés, bavarder ne compte plus), **Acharnement** (travailler sans
  énergie au prix de PV, réserve plus petite), **Pacte de la forêt** (cueillette doublée, une part de
  moins des arbres et des rochers).
- **Écran des talents** : molette pour zoomer, glisser pour se déplacer, clic pour prendre, clic droit
  pour retirer. Un nœud lointain montre le chemin le plus court et se prend en une fois si on a assez
  de points. À gauche : une recherche (« esquive », « pierre angulaire »…), les branches, et le total
  de tes bonus.
- **Apprivoisement** : on gagne la confiance en nourrissant (un repas par heure de jeu). La
  **chèvre-lichen** (blé, fève) est paisible ; le **hibou-lanterne** (dent de rongeur, fève) ne sort que
  la nuit ; le **loup-ronce** (ration, navet, dent de rongeur) attaque : il faut d'abord l'affaiblir
  sans le tuer, il se rend sous un tiers de sa vie. Frapper une créature paisible lui fait tout
  oublier. Confiance pleine, elle s'attache à toi s'il y a un abri libre dans le domaine : **enclos**,
  **tanière** ou **nichoir** (à construire, B).
- **Rôles** : la chèvre laisse du **lait** dans son enclos chaque matin après un jour où tu l'as
  nourrie (E sur l'enclos) ; le loup **garde** sa tanière et attaque tout ce qui approche à 6 cases ;
  le hibou te **suit**, éclaire la nuit et attaque ce qui t'approche. Une seule créature te suit au
  départ (la Sylve en ajoute). Tu passes à travers tes créatures, tes coups ne les touchent jamais ;
  épuisée, une créature rentre se reposer jusqu'au matin. Elles sont sauvegardées avec la vallée.

Tous ces réglages sont dans `assets/data/contenu.json`, lu par le serveur (règles) et le client
(noms) : on équilibre sans toucher au code. Le serveur le lit au démarrage (`-content`). La
constellation est dans `assets/data/constellation.json` (nœuds, positions, liens, modificateurs),
validée par le serveur : chaque nœud doit être relié au cœur et n'utiliser que des modificateurs connus.
Les talents pris sont sauvegardés par identifiant : on peut ajouter des nœuds, mais ni renommer, ni
supprimer, ni détacher ceux qui existent, sinon les joueurs les perdent.

Pour servir le client compilé directement depuis le serveur Go :

```sh
cd client && npm run build
cd ../server && go run ./cmd/lostvalley -static ../client/dist
# puis http://localhost:8080
```

## Ce qu'on peut faire (phase 4)

- **Trois villageois** arrivent un par un, le matin qui suit leur condition (une seule arrivée par
  matin) : **Bram**, forgeron de Valcendre, quand l'atelier est construit ; **Pimprenelle**, fée
  musicienne, quand une créature est apprivoisée ; **Ysolde**, herboriste elfe, quand le domaine a
  reculé la forêt (170 cases). Ils se promènent autour de leur coin et bloquent le passage.
- **Amitié** (par joueur et par villageois, 100 points par cœur) : la première discussion du jour
  rapporte 20 ; un cadeau par jour rapporte 80 s'il l'adore, 45 s'il l'aime, 20 sinon, et en retire 30
  s'il le déteste. Les goûts découverts sont retenus dans le navigateur (♥♥, ♥, ✗ dans la liste).
  À 2, 4, 6 et 8 cœurs, une **scène** se joue à la discussion suivante.
- **Romance**, ouverte à tous les personnages : l'amitié plafonne à 8 cœurs. Le **bouquet de
  lierre-cœur** (10 fibres, 5 fèves, à fabriquer avec R quand l'atelier existe) offert à 8 cœurs
  fait un couple, et le plafond passe à 10. Le **pendentif des racines** (20 pierres, 3 éclats de
  carapace) offert à 10 cœurs fait des fiançailles : le mariage a lieu 3 matins plus tard. Une
  romance à la fois par joueur, et un villageois pris ne l'est pas deux fois.
- **Mariage** : le conjoint emménage près du lit et aide chaque matin : Ysolde arrose 8 cultures,
  Bram répare clôtures et bâtiments, Pimprenelle nourrit les créatures apprivoisées.
- Tout est dans `assets/data/contenu.json` (`villageois`, `romance`) : dialogues par palier de
  cœurs, réactions, scènes, goûts, conditions d'arrivée.

## Potager et cuisine

- **Nouvelles cultures** : carotte, pomme de terre, tomate, fraisier et citrouille, en plus du
  navet, du blé et de la fève. Chaque récolte donne son produit, et parfois une graine en retour.
  La **tomate** et le **fraisier** restent en terre après la cueillette et redonnent quelques
  jours plus tard. Les nouvelles graines se trouvent en fauchant.
- **Marmite** (après l'atelier) : E devant elle ouvre le carnet de recettes. Un clic (ou 1–9)
  cuisine un plat avec ce qu'il y a dans le sac. Les recettes des variantes rares (navet-lune,
  blé d'ambre, fève-ronce) restent secrètes tant qu'on n'en a pas une en main.
- **Plats** : en main, E pour manger. Un plat rend de la vie et de l'énergie et donne un bonus
  jusqu'au matin (cœurs en plus, dégâts, esquive, récoltes plus généreuses...). Un seul bonus à
  la fois : le dernier plat mangé. Les recettes sont dans `contenu.json`, section `cuisine`.

## Organisation

| Dossier | Contenu |
| --- | --- |
| `server/` | Serveur Go : règles du monde, une goroutine par domaine, WebSocket (`coder/websocket`) |
| `server/internal/world` | Règles pures et testées : carte, outils, cultures, horloge, sauvegarde en instantané |
| `server/internal/store` | Sauvegarde : PostgreSQL (vallée en JSONB, joueurs à part) ou mémoire |
| `server/internal/game` | Boucle d'une instance de domaine, diffusion des événements, sauvegardes |
| `server/internal/transport` | Connexions WebSocket, poignée de main `hello` |
| `server/internal/protocol` | Messages JSON (miroir TypeScript dans `client/src/net/protocol.ts`) |
| `server/cmd/genassets` | Dessine tout l'art du jeu (décor, saisons, personnages, créatures) et génère la carte de la vallée |
| `client/` | Client Phaser 3 + TypeScript (Vite) ; HUD en HTML/CSS par-dessus le canvas |
| `assets/` | Cartes Tiled, images et données de jeu, lues **à la fois** par Phaser et par Go |

## Principes

- **Le serveur décide.** Le client envoie des intentions (`move`, `use`) et attend l'accusé
  `ack` avant l'action suivante. Il n'affiche que ce que le serveur confirme.
- **Le temps passe hors ligne.** L'horloge de la vallée avance même sans joueur (plus lentement),
  et les ressources repoussent selon l'heure réelle (arbre 3 min, rocher 5 min, herbes 90 s).
- **Une vallée qu'on reconnaît de loin.** La carte (128 × 112 cases) est dessinée par
  `server/cmd/genassets/valley.go` d'après les légendes du jeu : le Grand Orme couché, tronc creux
  qui enjambe la rivière et mène à Orme-Creux, la cité en anneaux autour de sa souche ; la Spirale
  des Fées ; le Lac du Croissant ; le Dragon Endormi ; l'Étang des Saules et ses pontons ; le Verger
  Oublié ; le Bois des Brumes. Les chemins forment des boucles. Les repères `lieu` (propriété `nom`)
  donnent le nom annoncé au joueur qui y entre. Le coin de la ferme (27 × 32 cases) ne change
  jamais, pour garder les parties sauvegardées ; hors de la ferme, un bâtiment sauvegardé qui n'a
  plus sa place est rendu en matériaux dans le coffre.
- **Une carte, deux lecteurs.** La carte est un export JSON de [Tiled](https://www.mapeditor.org/).
  Calques attendus : `sol` (tuiles, propriétés booléennes `bloquant`, `cultivable`, `eau` et
  `lisiere`, d'où viennent les créatures), `ressources` (objets de type `arbre`, `rocher` ou
  `herbes`) et `reperes` (objets `apparition`, `lit` (la case sous le lit doit être libre),
  `coffre`, et un rectangle `domaine` : le domaine de départ).
- **Art original.** Tout l'art est dessiné par `genassets`, sans fichier d'image extérieur : le sol
  (`ground.go`, une version verte, une d'automne, une d'hiver), les arbres par saison (`trees.go`), les
  personnages et créatures animés (`people.go`, `beasts.go`), les objets, cultures et bâtiments
  (`things.go`, `crops.go`, `houses.go`). `entities.png` ne sert plus qu'aux icônes de l'interface.
  Le découpage des planches est décrit dans `client/src/art.ts`, la lumière dans `sky.ts`, les
  papillons, feuilles et éclats dans `life.ts`. Une fois la carte retouchée dans Tiled, ne relance
  plus `genassets`, qui l'écraserait.

## Tests

```sh
cd server && go test -race ./...
cd client && npm test && npm run build
```

`TestNightIsTenseButWinnable` joue des nuits entières sur la vraie carte (critère de sortie de
la phase 2) : un défenseur qui utilise les bons outils doit gagner la plupart des nuits, et un
champ laissé seul doit être dévoré. `go test -short` le saute.

Le test PostgreSQL ne tourne que si `LV_TEST_DATABASE_URL` pointe vers une base jetable
(la CI en fournit une).

## Pas encore là

Saisons qui comptent pour les cultures (le calendrier défile, mais tout pousse en toute saison),
qualité des récoltes, vente, forge et amélioration des outils, arrosoir et fronde au combat,
bestiaire, humeur et élevage des créatures, montures, créatures qui voyagent avec leur joueur,
comptes, visites et permissions sur les bâtiments et le coffre (phase 5), personnalisation du
personnage. La confiance d'une créature sauvage n'est pas sauvegardée (seules les créatures
apprivoisées le sont). Les villageois n'ont pas encore d'emploi du temps (ils restent dehors la nuit),
ni de boutique, ni d'anniversaire.
