/** The Constellation des Racines as assets/data/constellation.json describes it. The server decides; these mirror its rules for the screen. */

export type NodeType = 'coeur' | 'petit' | 'notable' | 'angulaire';

export interface TalentNode {
  id: string;
  nom: string;
  type: NodeType;
  region: string;
  x: number;
  y: number;
  mods: Record<string, number>;
  description?: string;
}

export interface Constellation {
  noeuds: TalentNode[];
  liens: [string, string][];
}

export interface Graph {
  nodes: Map<string, TalentNode>;
  adj: Map<string, string[]>;
  heart: string;
}

export function graph(c: Constellation): Graph {
  const nodes = new Map(c.noeuds.map((n) => [n.id, n]));
  const adj = new Map<string, string[]>();
  for (const [a, b] of c.liens) {
    adj.set(a, [...(adj.get(a) ?? []), b]);
    adj.set(b, [...(adj.get(b) ?? []), a]);
  }
  const heart = c.noeuds.find((n) => n.type === 'coeur')?.id ?? '';
  return { nodes, adj, heart };
}

/** A node can be taken when it is linked to the heart or to a node already taken, and a point is left. */
export function canTake(g: Graph, taken: Set<string>, id: string, points: number): boolean {
  if (points <= 0 || taken.has(id) || id === g.heart || !g.nodes.has(id)) return false;
  return (g.adj.get(id) ?? []).some((n) => n === g.heart || taken.has(n));
}

/** Whether a node is next to what was taken: drawn as reachable even with no point left. */
export function reachable(g: Graph, taken: Set<string>, id: string): boolean {
  return canTake(g, taken, id, 1);
}

/** A taken node can be given back when every other taken node stays linked to the heart. */
export function canRefund(g: Graph, taken: Set<string>, id: string): boolean {
  if (!taken.has(id)) return false;
  const seen = new Set([g.heart]);
  const queue = [g.heart];
  while (queue.length) {
    const n = queue.shift()!;
    for (const m of g.adj.get(n) ?? []) {
      if (m === id || seen.has(m) || !taken.has(m)) continue;
      seen.add(m);
      queue.push(m);
    }
  }
  return seen.size === taken.size; // the heart, plus every taken node but this one
}

/**
 * The shortest way to a node from what is already taken: the nodes to take,
 * in order, ending with it. Empty when it is taken or cannot be reached.
 */
export function pathTo(g: Graph, taken: Set<string>, id: string): string[] {
  if (id === g.heart || taken.has(id) || !g.nodes.has(id)) return [];
  const from = new Map<string, string>();
  const seen = new Set([g.heart, ...taken]);
  const queue = [...seen];
  for (let i = 0; i < queue.length; i++) {
    const n = queue[i];
    if (n === id) break;
    for (const m of g.adj.get(n) ?? []) {
      if (seen.has(m)) continue;
      seen.add(m);
      from.set(m, n);
      queue.push(m);
    }
  }
  const path: string[] = [];
  for (let n: string | undefined = id; n && from.has(n); n = from.get(n)) path.unshift(n);
  return path;
}

const plain = (s: string) =>
  s
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[’‘]/g, "'")
    .toLowerCase();

/** Whether a node answers a search: every word is in its name, effects, description or type. */
export function matches(n: TalentNode, query: string): boolean {
  const words = plain(query).split(/\s+/).filter(Boolean);
  if (!words.length) return false;
  const effects = Object.entries(n.mods).map(([k, v]) => modLabel(k, v));
  const text = plain([n.nom, n.region, TYPE_LABEL[n.type], n.description ?? '', ...effects].join(' '));
  return words.every((w) => text.includes(w));
}

export const TYPE_LABEL: Record<NodeType, string> = {
  coeur: 'Cœur',
  petit: 'Petit nœud',
  notable: 'Nœud notable',
  angulaire: 'Pierre angulaire',
};

/** The branches, clockwise from the top: name, what they are about, and where they point (degrees). */
export const REGIONS: Record<string, { nom: string; theme: string; angle: number }> = {
  terre: { nom: 'Terre', theme: 'cultures', angle: -90 },
  foyer: { nom: 'Foyer', theme: 'cuisine', angle: -45 },
  sylve: { nom: 'Sylve', theme: 'créatures', angle: 0 },
  brume: { nom: 'Brume', theme: 'exploration, ruse', angle: 45 },
  lame: { nom: 'Lame', theme: 'combat', angle: 90 },
  veillee: { nom: 'Veillée', theme: 'villageois', angle: 135 },
  forge: { nom: 'Forge', theme: 'matériaux, énergie', angle: 180 },
  cueillette: { nom: 'Cueillette', theme: 'plantes sauvages', angle: 225 },
};

/** Modifiers that switch a keystone's rule on: its description says it all. */
const KEYSTONES: Record<string, string> = {
  mainVerte: 'Main verte',
  meneurDeMeute: 'Meneur de meute',
  jardinSauvage: 'Jardin sauvage',
  grandFestin: 'Grand festin',
  pacteForet: 'Pacte de la forêt',
  enfantBrume: 'Enfant de la brume',
  lameDeVerre: 'Lame de verre',
  coeurSurLaMain: 'Cœur sur la main',
  acharnement: 'Acharnement',
  amesLiees: 'Âmes liées',
};

export function isKeystoneMod(key: string): boolean {
  return key in KEYSTONES;
}

/** Sums the modifiers of the taken nodes. */
export function sumMods(g: Graph, taken: Iterable<string>): Record<string, number> {
  const out: Record<string, number> = {};
  for (const id of taken) {
    for (const [k, v] of Object.entries(g.nodes.get(id)?.mods ?? {})) out[k] = (out[k] ?? 0) + v;
  }
  return out;
}

const LABELS: Record<string, (v: number) => string> = {
  rendement: (v) => `+${v} % de chances de récolter une part en plus`,
  graineRetour: (v) => `+${v} % de chances de récupérer une graine`,
  mutation: (v) => `+${v} % de chances de mutation de tes semis`,
  arrosoir: (v) => `+${v} charges d'arrosoir`,
  rosee: (v) => `${v} % de chances que la rosée arrose tes semis secs`,
  economieEnergie: (v) => `${v} % de chances qu'un geste ne coûte pas d'énergie`,
  confiance: (v) => `${v} % de marche en moins pour apprivoiser`,
  production: (v) => `+${v} % de chances que tes bêtes produisent le double`,
  vieCompagnons: (v) => `+${v} PV pour tes créatures`,
  degatsCompagnons: (v) => `+${v} dégâts pour tes créatures`,
  imitation: (v) => `Ta créature invoquée répète ton geste ${v} fois de plus`,
  materiaux: (v) => `+${v} % de chances de bois ou pierre en plus`,
  energieMax: (v) => `${v < 0 ? '−' : '+'}${Math.abs(v)} énergie maximum`,
  economieConstruction: (v) => `-${v} % de matériaux pour construire`,
  cloture: (v) => `+${v} PV pour tes clôtures`,
  vieMax: (v) => `+${v} PV`,
  esquive: (v) => `${v} % de chances d'esquiver un coup`,
  nuit: (v) => `+${v} dégâts la nuit`,
  degatsHoue: (v) => `+${v} dégâts à la houe`,
  degatsFaux: (v) => `+${v} dégâts à la faux`,
  degatsHache: (v) => `+${v} dégâts à la hache`,
  degatsPioche: (v) => `+${v} dégâts à la pioche`,
  vueBrume: (v) => `Tu vois ${v} case${v > 1 ? 's' : ''} plus loin dans la brume`,
  croissance: (v) => `${v} % de chances qu'une culture arrosée gagne un jour de plus`,
  arrosageLarge: (v) => `${v} % de chances d'arroser aussi les deux cases voisines`,
  patience: (v) => `Tes cultures tiennent ${v} jour${v > 1 ? 's' : ''} sec${v > 1 ? 's' : ''} de plus avant de faner`,
  platDouble: (v) => `+${v} % de chances de cuisiner un plat de plus`,
  soinRepas: (v) => `+${v} PV rendu${v > 1 ? 's' : ''} par tout ce que tu manges`,
  energieRepas: (v) => `+${v} énergie rendue par tes plats`,
  epargneIngredients: (v) => `${v} % de chances de cuisiner sans user les ingrédients`,
  rationDouble: (v) => `+${v} % de chances d'une ration de plus par récolte séchée`,
  cueillette: (v) => `+${v} % de chances d'une part de plus en cueillant à la main`,
  repousseVive: (v) => `Ce que tu récoltes dans la nature repousse ${v} % plus vite`,
  grainesFauchage: (v) => `+${v} % de chances de trouver une graine en fauchant`,
  oubliFauchage: (v) => `+${v} % de chances de trouver une graine d'oubli en fauchant`,
  discretion: (v) => `Les créatures te repèrent de ${v} case${v > 1 ? 's' : ''} moins loin`,
  butin: (v) => `+${v} % de chances d'une part de plus de chaque butin`,
  embuscade: (v) => `+${v} dégâts aux créatures qui ne t'ont pas repéré`,
  critique: (v) => `${v} % de chances qu'un coup fasse le double de dégâts`,
  armure: (v) => `-${v} dégât${v > 1 ? 's' : ''} à chaque coup reçu (1 au minimum)`,
  secondSouffle: (v) => `+${v} PV quand tu abats une créature`,
  amitie: (v) => `+${v} % d'amitié gagnée avec les villageois`,
  bavardage: (v) => `+${v} points d'amitié à la première discussion du jour`,
  cadeauGarde: (v) => `${v} % de chances de garder l'objet offert`,
  veille: (v) => `+${v} énergie au réveil après un évanouissement`,
  doubleCoup: (v) => `${v} % de chances qu'un coup sur un arbre ou un rocher compte double`,
  reparation: (v) => `Tes clôtures regagnent ${v} PV chaque matin`,
  armureCompagnons: (v) => `-${v} dégât${v > 1 ? 's' : ''} à chaque coup reçu par tes créatures (1 au minimum)`,
  stockHabitat: (v) => `Tes abris gardent ${v} produit${v > 1 ? 's' : ''} de plus`,
};

/** "+5 % de chances de récolter une part en plus" */
export function modLabel(key: string, value: number): string {
  return KEYSTONES[key] ?? LABELS[key]?.(value) ?? `${key} ${value}`;
}

const ICONS: Record<string, string> = {
  rendement: 'ble', graineRetour: 'graine', mutation: 'graine-oubli', arrosoir: 'arrosoir', rosee: 'goutte',
  croissance: 'pousse', arrosageLarge: 'pluie', patience: 'soleil', economieEnergie: 'eclair', energieMax: 'eclair', veille: 'lune',
  confiance: 'patte', production: 'lait-de-chevre', vieCompagnons: 'patte', degatsCompagnons: 'dent-de-rongeur',
  imitation: 'patte', armureCompagnons: 'bouclier', stockHabitat: 'lait-de-chevre',
  materiaux: 'bois', economieConstruction: 'marteau', cloture: 'marteau', reparation: 'marteau', doubleCoup: 'hache',
  vieMax: 'coeur', secondSouffle: 'coeur', esquive: 'plume-noire', armure: 'bouclier', nuit: 'lune', critique: 'eclat',
  degatsHoue: 'houe', degatsFaux: 'faux', degatsHache: 'hache', degatsPioche: 'pioche',
  platDouble: 'marmite', soinRepas: 'tarte-aux-fraises', energieRepas: 'galette-de-ble', epargneIngredients: 'marmite', rationDouble: 'ration',
  cueillette: 'panier', repousseVive: 'pousse', grainesFauchage: 'fibre', oubliFauchage: 'graine-oubli',
  vueBrume: 'oeil', discretion: 'oeil', butin: 'eclat-de-carapace', embuscade: 'epine',
  amitie: 'coeur', bavardage: 'bulle', cadeauGarde: 'cadeau',
  mainVerte: 'pousse', meneurDeMeute: 'dent-de-rongeur', jardinSauvage: 'graine-oubli', grandFestin: 'marmite', pacteForet: 'panier',
  enfantBrume: 'oeil', lameDeVerre: 'eclat', coeurSurLaMain: 'cadeau', acharnement: 'eclair', amesLiees: 'patte',
};

/** The icon of a node: that of its first effect. */
export function nodeIcon(n: TalentNode): string {
  return n.type === 'coeur' ? 'bouquet-de-lierre' : (ICONS[Object.keys(n.mods)[0]] ?? '');
}

/** Where the experience bar stands, 0 to 1. */
export function levelProgress(xp: number, levelXp: number, nextXp: number): number {
  if (nextXp <= levelXp) return 1;
  return Math.min(1, Math.max(0, (xp - levelXp) / (nextXp - levelXp)));
}
