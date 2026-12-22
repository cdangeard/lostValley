import Phaser from 'phaser';
import { ActionPacer, STEP_MS, type Action } from '../ActionPacer';
import { LocalClock, cropStage, darkness } from '../clock';
import { ConstellationPanel } from '../constellationPanel';
import type { Content } from '../content';
import { BUILDING_FRAMES } from '../buildingFrames';
import { DISMANTLE, Hud } from '../hud';
import { Menu, type Page } from '../menu';
import { VillagePanel } from '../villagePanel';
import { CookPanel } from '../cookPanel';
import { Connection, playerId, serverUrl } from '../net/Connection';
import type {
  BuildingView,
  CardView,
  CreatureView,
  Dir,
  HitMsg,
  PlayerView,
  NoticeMsg,
  PlotView,
  ResourceView,
  ServerMessage,
  TurnView,
  VillagerView,
} from '../net/protocol';
import { BUFFER_MS, DirInput } from '../input';
import { findPath, dirTo } from '../path';
import { footprint, footprintTiles } from '../placement';
import { describe as describeTarget, type Hint, type TileInfo, type Tone } from '../target';
import { F_STELE, TREE_FOOT, natureFrame, nodeBlocks, shadowSize, treeFrame } from '../nature';
import { Scenery } from '../scenery';
import { Places } from '../places';
import { MistLayer, mistFromMap, mistSight } from '../mist';
import type { Constellation } from '../talents';
import { stepsOf, submitBelow, tamable, tamingCard, type TamingContext } from '../taming';

const TILE = 16;
// Must match the names in the Tiled map (see server/internal/world/tiled.go).
const LAYER_GROUND = 'sol';
const LAYER_MARKERS = 'reperes';
const MARKER_BED = 'lit';
const MARKER_CHEST = 'coffre';
const MARKER_STELE = 'stele';
const MARKER_PLACE = 'lieu';
const LANTERN = 'lanterne-des-brumes';

// Frames of sprites/entities.png (see server/cmd/genassets; wild plants in nature.ts).
const PLAYER_FRAMES: Record<Dir, number> = { down: 6, left: 7, right: 8, up: 9 };
const F_BED = 10;
const F_SOIL_DRY = 11;
const F_SOIL_WET = 12;
const STAGE_FRAMES = { seed: 13, sprout: 14, young: 15 };
const RIPE_FRAMES: Record<string, number> = {
  navet: 16,
  ble: 17,
  feve: 18,
  'navet-lune': 19,
  'ble-ambre': 20,
  'feve-ronce': 21,
  carotte: 52,
  'pomme-de-terre': 53,
  tomate: 54,
  fraise: 55,
  citrouille: 56,
};
const F_WITHERED = 22;
const F_WEEDS = 23;
const CREATURE_FRAMES: Record<string, [up: number, burrowed: number]> = {
  'rongeur-racine': [24, 25],
  'corbeau-voleur': [26, 26],
  ronceau: [27, 27],
  'scarabee-galet': [28, 28],
  'chevre-lichen': [39, 39],
  'loup-ronce': [40, 41], // second frame: lying down, subdued
  'hibou-lanterne': [42, 42],
};
const F_CHEST = 38;
const VILLAGER_FRAMES: Record<string, number> = { bram: 49, ysolde: 50, pimprenelle: 51 };

const DIR_STEP: Record<Dir, [number, number]> = { up: [0, -1], down: [0, 1], left: [-1, 0], right: [1, 0] };
const DIR_NAMES = ['up', 'down', 'left', 'right'] as const;

// The colour of the target tile's corners, by what E would do there.
const TONE_COLORS: Record<Tone, [color: number, alpha: number]> = {
  none: [0xf3ead2, 0.35],
  idle: [0xf3ead2, 0.6],
  work: [0xf3d27a, 0.95],
  harvest: [0x9be36b, 1],
  foe: [0xff7a5c, 1],
  friend: [0xf6a6c0, 0.95],
  home: [0x9fd0f0, 0.95],
  blocked: [0xd9a08a, 0.7],
};
const LABEL_FONT = '"Jersey 10", system-ui, sans-serif';

/** A walk the player asked for with a click: steps, then turn to face the target, then maybe act. */
interface Route {
  steps: Dir[];
  face: Dir | null;
  act: boolean;
  goal: [number, number];
}

// What a refused action means to the player. Silent ones are left out.
const REASONS: Record<string, string> = {
  wrong_tool: "Ce n'est pas le bon outil.",
  exhausted: 'Trop fatigué… Va dormir.',
  empty_can: "L'arrosoir est vide : remplis-le à la rivière.",
  no_item: "Tu n'as plus cet objet.",
  cannot_build: 'On ne peut pas construire ici : il faut un terrain libre, dans le domaine.',
  needs_plan: "Il faut d'abord un atelier (ou d'autres bâtiments en dépendent).",
  missing_materials: 'Il manque des matériaux dans le sac.',
  full_health: 'Tu es déjà en pleine forme.',
  not_now: 'Pas question de dormir avec une bête dans les parages !',
  no_point: 'Pas de point de talent : il faut un niveau de plus.',
  not_linked: 'Ce nœud doit toucher un nœud déjà pris.',
  not_leaf: "D'autres nœuds en dépendent : retire-les d'abord.",
  no_oblivion: "Il faut une graine d'oubli pour retirer un point.",
  tired: 'Elle est épuisée : elle se repose dans sa carte jusqu’à demain.',
  green_thumb: "Main verte : ton arrosoir n'arrose plus, tes semis se débrouillent.",
  occupied: 'Une créature y vit : on ne démonte pas sa maison.',
};
const NOTICES: Record<string, string> = {
  morning: 'Une nouvelle journée commence. Partie sauvegardée.',
  fainted: "Tu t'es effondré de fatigue… Réveil à la maison, avec moins d'énergie.",
  waiting: 'Au lit. La nuit passera quand tout le monde dormira.',
  ko: 'Tu es tombé… Réveil à la maison. Le sac et tout son contenu sont perdus.',
  wave: 'Des nuisibles sortent de la forêt et foncent sur les champs !',
  wave_over: "L'aube chasse les nuisibles vers la forêt.",
  uprooted: 'Souche arrachée : le domaine s’agrandit.',
  dried: 'Rations séchées récupérées.',
  drying: 'Récoltes suspendues : elles seront sèches demain matin.',
};

interface PlayerSprite {
  view: PlayerView;
  sprite: Phaser.GameObjects.Sprite;
  label: Phaser.GameObjects.Text;
}

interface CreatureSprite {
  view: CreatureView;
  sprite: Phaser.GameObjects.Sprite;
  bar: Phaser.GameObjects.Graphics;
  warn: Phaser.GameObjects.Rectangle[];
  tag: Phaser.GameObjects.Image; // a little heart over a tamed creature
  glow?: Phaser.GameObjects.Image; // the owl's lantern at night
  alert: Phaser.GameObjects.Text; // "!" when it spotted someone, "?" when it lost them
}

/** A creature that attacks: tamed, peaceful and subdued ones do not. */
function hostile(v: CreatureView): boolean {
  return !v.owner && !v.peaceful && !v.submissive;
}

interface VillagerSprite {
  view: VillagerView;
  sprite: Phaser.GameObjects.Sprite;
  label: Phaser.GameObjects.Text;
}

interface BuildingSprite {
  view: BuildingView;
  parts: Phaser.GameObjects.Image[];
  label: Phaser.GameObjects.Text;
}

interface PlotSprite {
  view: PlotView;
  soil: Phaser.GameObjects.Image;
  plant: Phaser.GameObjects.Image;
}

/** The valley: draws what the server says, and sends what the player wants. */
export class ValleyScene extends Phaser.Scene {
  private conn!: Connection;
  private hud!: Hud;
  private menu!: Menu;
  private talents!: ConstellationPanel;
  private village!: VillagePanel;
  private cook!: CookPanel;
  private villagers = new Map<string, VillagerSprite>();
  private lastGift = ''; // the item just given, to learn the villager's taste
  private holdUse = false; // E closed a dialogue: wait for it to be released
  private tools: string[] = [];
  private me = '';
  private players = new Map<string, PlayerSprite>();
  private resources = new Map<number, { view: ResourceView; sprite: Phaser.GameObjects.Sprite; shadow?: Phaser.GameObjects.Image }>();
  private scenery!: Scenery;
  private mist: MistLayer | null = null;
  private meal = '';
  private lanterns = new Map<number, Phaser.GameObjects.Image>(); // the glow of each grown lanterne des brumes
  private faded = new Set<Phaser.GameObjects.Image | Phaser.GameObjects.Sprite>();
  private plots = new Map<string, PlotSprite>();
  private creatures = new Map<number, CreatureSprite>();
  private bag: Record<string, number> = {};
  private cards: CardView[] = [];
  private buildings = new Map<number, BuildingSprite>();
  private claim = '';
  private claimLayer!: Phaser.GameObjects.Graphics;
  private ghost!: Phaser.GameObjects.Graphics;
  private building = ''; // what the build menu has chosen: a kind, DISMANTLE or ''
  private turn: TurnView = { engaged: false, ready: false, tick: 0 };
  private chestTile: [number, number] | null = null;
  private bedTile: [number, number] | null = null;
  private places = new Places([]);
  private steles = new Set<string>(); // "x,y" of the old standing stones
  private resourceAt = new Map<string, number>(); // "x,y" → resource id
  private welcomed = false; // past the first state: new resources are seedlings coming up
  private groundLayer!: Phaser.Tilemaps.TilemapLayer;
  private pacer = new ActionPacer();
  private clock = new LocalClock();
  private selected = '';
  private target!: Phaser.GameObjects.Graphics;
  private hover: [number, number] | null = null;
  private dirs = new DirInput();
  private useAt = -Infinity; // when E was last pressed, so a quick tap is never lost
  private lastSent: Action['kind'] | '' = '';
  private route: Route | null = null;
  private fromRoute = false; // the wanted action comes from the route
  private routeSeq = 0;
  private moveSeq = 0; // the last move or turn sent, to undo its prediction if refused
  private localFacing: Dir | null = null; // where the player looks before the server confirms
  private pending: { x: number; y: number } | null = null; // the step shown before the server confirms
  private hint: Hint = { verb: '', tone: 'none' };
  private hurt = false; // below full health: food in hand gets eaten
  private night!: Phaser.GameObjects.Rectangle;
  private rain!: Phaser.GameObjects.Particles.ParticleEmitter;
  private keys!: Record<'up' | 'down' | 'left' | 'right' | 'use' | 'wait', Phaser.Input.Keyboard.Key[]>;

  constructor() {
    super('valley');
  }

  create(): void {
    const map = this.make.tilemap({ key: 'valley' });
    const tiles = map.addTilesetImage('terrain', 'terrain');
    if (!tiles) throw new Error('tileset "terrain" missing from the map');
    this.groundLayer = map.createLayer(LAYER_GROUND, tiles, 0, 0)!;
    // The tiles keep the logic; what shows is the painted scenery.
    this.groundLayer.setVisible(false);

    const markers = map.getObjectLayer(LAYER_MARKERS)?.objects ?? [];
    this.scenery = new Scenery(this, map, markers);
    const mistField = mistFromMap(map);
    if (mistField) this.mist = new MistLayer(this, mistField);
    for (const [name, frame] of [[MARKER_BED, F_BED], [MARKER_CHEST, F_CHEST]] as const) {
      const o = markers.find((m) => m.name === name);
      if (!o) continue;
      const tx = Math.floor((o.x ?? 0) / TILE);
      const ty = Math.floor((o.y ?? 0) / TILE);
      if (name === MARKER_BED) this.bedTile = [tx, ty];
      else this.chestTile = [tx, ty];
      this.add.image(tx * TILE + TILE / 2, ty * TILE + TILE / 2, 'entities', frame).setDepth(ty * TILE + TILE / 2 + 0.1);
      this.scenery.shadow(tx * TILE + TILE / 2 + 1, ty * TILE + TILE - 2, 16, 5);
    }
    for (const o of markers.filter((m) => m.name === MARKER_STELE)) {
      const tx = Math.floor((o.x ?? 0) / TILE);
      const ty = Math.floor((o.y ?? 0) / TILE);
      this.steles.add(`${tx},${ty}`);
      this.add.image(tx * TILE + TILE / 2, ty * TILE + TILE / 2, 'entities', F_STELE).setDepth(ty * TILE + TILE / 2);
      this.scenery.shadow(tx * TILE + TILE / 2 + 2, ty * TILE + TILE - 2, 14, 5);
    }
    this.places = new Places(
      markers
        .filter((m) => m.name === MARKER_PLACE)
        .map((m) => ({
          name: String((m.properties as { name: string; value: unknown }[] | undefined)?.find((p) => p.name === 'nom')?.value ?? ''),
          x: (m.x ?? 0) / TILE,
          y: (m.y ?? 0) / TILE,
          w: (m.width ?? 0) / TILE,
          h: (m.height ?? 0) / TILE,
        })),
    );
    this.claimLayer = this.add.graphics().setDepth(0.6).setVisible(false);
    this.ghost = this.add.graphics().setDepth(1e6 + 1);

    this.cameras.main.setBounds(0, 0, map.widthInPixels, map.heightInPixels);
    this.fitZoom();
    this.scale.on('resize', () => this.fitZoom());

    this.target = this.add.graphics().setDepth(1e6);

    // Night: one dark veil over the whole map, thicker as the hours pass.
    this.night = this.add
      .rectangle(0, 0, map.widthInPixels, map.heightInPixels, 0x0b1640)
      .setOrigin(0, 0)
      .setDepth(2e6)
      .setAlpha(0);

    const g = this.add.graphics();
    g.fillStyle(0xb9d4f0, 0.8).fillRect(0, 0, 1, 4);
    g.generateTexture('drop', 1, 4);
    g.destroy();
    this.rain = this.add.particles(0, 0, 'drop', {
      x: { min: 0, max: 1 },
      speedY: { min: 220, max: 280 },
      speedX: -30,
      lifespan: 900,
      quantity: 3,
      frequency: 30,
      alpha: { start: 0.7, end: 0.2 },
      emitting: false,
    });
    this.rain.setDepth(2e6 + 1);

    const kb = this.input.keyboard!;
    const k = (code: number) => kb.addKey(code, true);
    const K = Phaser.Input.Keyboard.KeyCodes;
    // Arrows, ZQSD (AZERTY) and WASD (QWERTY) all work.
    this.keys = {
      up: [k(K.UP), k(K.Z), k(K.W)],
      down: [k(K.DOWN), k(K.S)],
      left: [k(K.LEFT), k(K.Q), k(K.A)],
      right: [k(K.RIGHT), k(K.D)],
      use: [k(K.SPACE), k(K.E)],
      wait: [k(K.X)],
    };
    // Arrows go through DirInput: a tap turns, holding walks.
    for (const dir of DIR_NAMES) {
      for (const key of this.keys[dir]) {
        key.on('down', () => {
          if (this.talents.open) return;
          this.route = null;
          this.dirs.press(dir, this.time.now, this.facing());
        });
        key.on('up', () => {
          if (!this.keys[dir].some((other) => other.isDown)) this.dirs.release(dir);
        });
      }
    }
    k(K.I).on('down', () => this.openPage('sac'));
    k(K.B).on('down', () => this.openPage('construire'));
    k(K.T).on('down', () => this.openPage('talents'));
    k(K.R).on('down', () => this.openPage('villageois'));
    k(K.H).on('down', () => this.openPage('aide'));
    k(K.TAB).on('down', () => this.openPage(this.menu.page ?? this.menu.lastPage));
    for (const key of this.keys.use) {
      key.on('down', () => {
        if (this.village.talking) {
          this.holdUse = true;
          this.village.advance();
        } else {
          this.useAt = this.time.now;
        }
      });
    }
    k(K.ESC).on('down', () => this.closePanels());
    // 1–9 pick a hotbar slot; AZERTY rows send the same key codes.
    const digits = [K.ONE, K.TWO, K.THREE, K.FOUR, K.FIVE, K.SIX, K.SEVEN, K.EIGHT, K.NINE];
    const numpad = [K.NUMPAD_ONE, K.NUMPAD_TWO, K.NUMPAD_THREE, K.NUMPAD_FOUR, K.NUMPAD_FIVE, K.NUMPAD_SIX,
      K.NUMPAD_SEVEN, K.NUMPAD_EIGHT, K.NUMPAD_NINE];
    [digits, numpad].forEach((codes) =>
      codes.forEach((code, i) =>
        k(code).on('down', (_key: Phaser.Input.Keyboard.Key, ev: KeyboardEvent) => {
          if (this.talents.open) return;
          // Shift+1…5: summon the creature of that card (again: send it back).
          if (ev?.shiftKey) {
            if (i < this.cards.length) this.conn.send({ t: 'card', seq: 0, slot: i, op: 'invoquer' });
            return;
          }
          if (this.hud.buildOpen) this.pickBuilding(this.hud.buildKinds[i]);
          else if (this.cook.open) this.cook.pick(i);
          else this.pick(i);
        }),
      ),
    );
    // The mouse: hovering shows the tile, a click walks there or acts on it.
    this.input.on('pointermove', (ptr: Phaser.Input.Pointer) => {
      this.hover = ptr.wasTouch ? null : [Math.floor(ptr.worldX / TILE), Math.floor(ptr.worldY / TILE)];
    });
    this.input.on('pointerdown', (ptr: Phaser.Input.Pointer) => {
      if (ptr.button !== 0) return;
      this.clickTile(Math.floor(ptr.worldX / TILE), Math.floor(ptr.worldY / TILE));
    });
    this.game.canvas.addEventListener('mouseleave', () => (this.hover = null));
    // Keys released while the window was away never send their 'up': forget them.
    this.game.events.on(Phaser.Core.Events.BLUR, () => this.dirs.clear());
    this.game.events.on(Phaser.Core.Events.HIDDEN, () => this.dirs.clear());
    this.input.on('wheel', (_p: unknown, _o: unknown, _dx: number, dy: number) => {
      if (!this.talents.open) this.cycle(dy > 0 ? 1 : -1);
    });
    this.makeGlowTexture();

    this.hud = new Hud(
      this.cache.json.get('contenu') as Content,
      {
        pick: (i) => this.pick(i),
        pickBuilding: (kind) => this.pickBuilding(kind),
        chest: (op, item) => this.conn.send({ t: 'chest_move', seq: 0, op, item, count: 0 }),
        card: (slot, op) => this.conn.send({ t: 'card', seq: 0, slot, op }),
        use: () => (this.useAt = this.time.now),
        cancel: () => this.closePanels(),
      },
    );
    this.menu = new Menu((page) => (page ? this.openPage(page) : this.closePanels()));
    this.fitZoom();
    this.talents = new ConstellationPanel(
      this.cache.json.get('constellation') as Constellation,
      (nodes) => nodes.forEach((node) => this.conn.send({ t: 'talent', seq: 0, node, op: 'prendre' })),
      (node) => this.conn.send({ t: 'talent', seq: 0, node, op: 'retirer' }),
      () => this.closePanels(),
    );
    this.village = new VillagePanel(
      this.content,
      (_villager, item) => {
        this.lastGift = item;
        this.conn.send({ t: 'use', seq: 0, item });
      },
      (item) => this.conn.send({ t: 'craft', seq: 0, item }),
      () => {
        this.lastGift = '';
      },
    );
    this.cook = new CookPanel(
      this.content,
      (dish) => this.conn.send({ t: 'cook', seq: 0, dish }),
      () => this.closePanels(),
    );
    this.conn = new Connection({
      url: serverUrl(),
      playerId: playerId(),
      onMessage: (msg) => this.onMessage(msg),
      onState: (state) => {
        if (state !== 'online') this.pacer.reset();
        this.hud.setConnection(state, this.players.size);
      },
    });
    this.conn.open();
    this.events.once(Phaser.Scenes.Events.SHUTDOWN, () => this.conn.close());
  }

  update(time: number, delta: number): void {
    this.scenery.update(time, delta);
    this.fadeCrowns();
    const wanted = this.wantedAction(time);
    const fromRoute = this.fromRoute;
    const next = this.pacer.next(time, wanted);
    if (next) {
      const a = next.action;
      const seq = next.seq;
      let sent = false;
      switch (a.kind) {
        case 'face':
          sent = this.conn.send({ t: 'move', seq, dir: a.dir, face: true });
          if (sent) {
            this.dirs.sent(a, time);
            this.moveSeq = seq;
            this.predictFacing(a.dir);
          }
          break;
        case 'move':
          sent = this.conn.send({ t: 'move', seq, dir: a.dir });
          if (sent) {
            this.dirs.sent(a, time);
            this.moveSeq = seq;
            this.predictStep(a.dir);
            if (fromRoute && this.route) {
              this.route.steps.shift();
              this.routeSeq = seq;
            }
          }
          break;
        case 'use':
          sent = this.conn.send({ t: 'use', seq, item: a.item });
          if (sent) this.swing();
          break;
        case 'wait':
          sent = this.conn.send({ t: 'wait', seq });
          break;
        case 'build':
          sent = this.conn.send({ t: 'build', seq, kind: a.building, x: a.x, y: a.y });
          break;
        case 'dismantle':
          sent = this.conn.send({ t: 'dismantle', seq });
          break;
      }
      if (!sent) this.pacer.reset();
      else {
        this.lastSent = a.kind;
        if (a.kind === 'move') this.hud.did('marcher');
        if (a.kind === 'use') this.hud.did('agir');
        // A key took over from a click, or the click's action went out: the route is done.
        if (!fromRoute && (a.kind === 'move' || a.kind === 'face')) this.route = null;
        if (fromRoute && a.kind !== 'move' && a.kind !== 'face') this.route = null;
        if (a.kind === 'use' || a.kind === 'build' || a.kind === 'dismantle') this.useAt = -Infinity;
      }
    }
    this.updateTarget(time);
    this.updateTamingCard();
    this.updateGhost();
    this.updateSky();
    this.updateMist(time, delta);
    this.updateGlows();
  }

  private wantedAction(now: number): Action | null {
    this.fromRoute = false;
    if (this.talents.open) {
      this.dirs.clear();
      return null;
    }
    const down = (keys: Phaser.Input.Keyboard.Key[]) => keys.some((key) => key.isDown);
    if (this.holdUse && !down(this.keys.use)) this.holdUse = false;
    const intent = this.dirs.want(now, this.facing());
    if (this.village.talking) {
      // Walking away ends the conversation.
      if (intent || this.dirs.holding) this.village.close();
      else return null;
    }
    if (intent && this.hud.chestOpen) this.hud.showChest(false);
    if (intent && this.cook.open) this.cook.show(false);
    // Turning in place is free, even au pas.
    if (intent?.kind === 'face') return intent;
    // Au pas, nothing else goes out until the world waits for us.
    if (this.turn.engaged && !this.turn.ready) return null;

    const useHeld = down(this.keys.use) && !this.holdUse;
    const useTapped = now - this.useAt < BUFFER_MS;
    if (intent) {
      // E held while walking: act on the tile ahead, step, act again… one tile at a time.
      const working = useHeld && !this.building && !this.hud.chestOpen && !this.cook.open;
      if (working && this.lastSent !== 'use' && intent.dir === this.facing()) return { kind: 'use', item: this.selected };
      return intent;
    }
    if (this.route) {
      const step = this.route.steps[0];
      if (step) {
        this.fromRoute = true;
        return { kind: 'move', dir: step };
      }
      if (this.route.face && this.route.face !== this.facing()) {
        this.fromRoute = true;
        return { kind: 'face', dir: this.route.face };
      }
      if (!this.route.act) {
        this.route = null;
      } else {
        // Kept until the action really goes out (the pacer may still be busy).
        const action = this.useAction();
        if (!action) this.route = null;
        else this.fromRoute = true;
        return action;
      }
    }
    if (down(this.keys.wait) && this.turn.engaged) return { kind: 'wait' };
    if (useHeld || useTapped) return this.useAction();
    return null;
  }

  /** What E does: build, take down, or use the item in hand. */
  private useAction(): Action | null {
    if (this.building === DISMANTLE) return { kind: 'dismantle' };
    if (this.building) {
      const spot = this.buildSpot();
      if (spot) return { kind: 'build', building: this.building, x: spot.x, y: spot.y };
      return null;
    }
    if (this.hud.chestOpen || this.holdUse) return null;
    return { kind: 'use', item: this.selected };
  }

  // ---------- movement: prediction, clicks ----------

  /** Where the player looks, counting a turn the server has not confirmed yet. */
  private facing(): Dir | undefined {
    return this.localFacing ?? this.players.get(this.me)?.view.facing;
  }

  private predictFacing(dir: Dir): void {
    const me = this.players.get(this.me);
    if (!me) return;
    this.localFacing = dir;
    me.sprite.setFrame(PLAYER_FRAMES[dir]);
  }

  /** Start the step on screen right away when the way looks free; the server confirms or undoes it. */
  private predictStep(dir: Dir): void {
    this.predictFacing(dir);
    const me = this.players.get(this.me);
    if (!me || me.view.sleeping) return;
    const from = this.pending ?? me.view;
    const x = from.x + DIR_STEP[dir][0];
    const y = from.y + DIR_STEP[dir][1];
    if (!this.walkable(x, y)) return;
    this.pending = { x, y };
    this.puff(me.sprite.x, me.sprite.y + 6);
    this.slide(me, x, y);
  }

  private slide(p: PlayerSprite, tx: number, ty: number): void {
    const x = tx * TILE + TILE / 2;
    const y = ty * TILE + TILE / 2;
    this.tweens.killTweensOf([p.sprite, p.label]);
    p.sprite.setScale(1);
    this.tweens.add({ targets: p.sprite, x, y, duration: STEP_MS, ease: 'Linear' });
    this.tweens.add({ targets: p.label, x, y: y - 11, duration: STEP_MS, ease: 'Linear' });
    // A little hop on each step.
    this.tweens.add({ targets: p.sprite, scaleY: 0.92, duration: STEP_MS / 2, yoyo: true, ease: 'Sine.easeInOut' });
    p.sprite.setDepth(y + 0.5);
  }

  /** The server refused a move: put the player back where it says. */
  private undoPrediction(): void {
    const me = this.players.get(this.me);
    if (this.pending && me) this.slide(me, me.view.x, me.view.y);
    this.pending = null;
  }

  /** A client-side guess of whether the player may step on a tile (world.Domain.Walkable). */
  private walkable(x: number, y: number): boolean {
    const layer = this.groundLayer.layer;
    if (x < 0 || y < 0 || x >= layer.width || y >= layer.height) return false;
    if (this.groundLayer.getTileAt(x, y)?.properties?.bloquant) return false;
    const at = (t: [number, number] | null) => t !== null && t[0] === x && t[1] === y;
    if (at(this.bedTile) || at(this.chestTile) || this.steles.has(`${x},${y}`)) return false;
    const r = this.resourceOn(x, y);
    if (r && nodeBlocks(r, this.content)) return false;
    for (const b of this.buildings.values()) {
      if (x >= b.view.x && x < b.view.x + b.view.w && y >= b.view.y && y < b.view.y + b.view.h) return false;
    }
    // A tamed creature is no obstacle: the server swaps places with it.
    for (const c of this.creatures.values()) if (c.view.x === x && c.view.y === y && !c.view.owner) return false;
    for (const v of this.villagers.values()) if (v.view.x === x && v.view.y === y) return false;
    return true;
  }

  /** A click on the map: act on a neighbouring tile, or walk to a farther one. */
  private clickTile(x: number, y: number): void {
    const me = this.players.get(this.me);
    if (!me || this.talents.open || this.village.talking || this.dirs.holding) return;
    this.hud.showChest(false);
    this.cook.show(false);
    // From where the player is shown, which may be a step ahead of the server.
    const from = this.pending ?? me.view;
    if (from.x === x && from.y === y) return;
    const dir = dirTo(from.x, from.y, x, y);
    if (dir) {
      // While placing a building, a click next door only turns there: E or the hint places it.
      this.route = { steps: [], face: dir, act: !this.building, goal: [x, y] };
      return;
    }
    const path = findPath(from.x, from.y, x, y, (tx, ty) => this.walkable(tx, ty), 4000);
    if (!path) {
      this.hud.say('Pas de chemin par là.', 1400);
      this.route = null;
      return;
    }
    this.route = { ...path, act: false, goal: [x, y] };
  }

  /** What stands on a tile, as far as the client knows. */
  private tileInfo(x: number, y: number): TileInfo {
    const info: TileInfo = { bag: this.bag };
    const r = this.resourceOn(x, y);
    if (r) info.resource = { kind: r.kind, stage: r.stage, depleted: r.depleted };
    info.stele = this.steles.has(`${x},${y}`);
    const plot = this.plots.get(`${x},${y}`);
    if (plot) info.plot = plot.view;
    for (const c of this.creatures.values()) {
      if (c.view.x === x && c.view.y === y) {
        const v = c.view;
        info.creature = {
          kind: v.kind,
          hostile: hostile(v),
          mine: v.owner === this.me,
          owned: !!v.owner,
          submissive: v.submissive,
          sated: v.sated,
          mode: v.mode,
          step: v.step,
          other: !!v.tamer && v.tamer !== this.me,
        };
      }
    }
    for (const v of this.villagers.values()) {
      if (v.view.x === x && v.view.y === y) info.villager = this.content.villageois?.[v.view.id]?.nom ?? v.view.id;
    }
    for (const b of this.buildings.values()) {
      if (x >= b.view.x && x < b.view.x + b.view.w && y >= b.view.y && y < b.view.y + b.view.h) info.building = b.view.kind;
    }
    if (info.building) {
      const out = [...this.creatures.values()].find((c) => c.view.owner === this.me && c.view.mode === 'suit');
      const habitat = out ? this.content.creatures[out.view.kind]?.apprivoisement?.habitat : undefined;
      if (habitat === info.building) {
        const b = [...this.buildings.values()].find((b) => x >= b.view.x && x < b.view.x + b.view.w && y >= b.view.y && y < b.view.y + b.view.h);
        const taken = [...this.creatures.values()].some((c) => c.view.owner && c.view.home === b?.view.id);
        info.installHere = !taken;
      }
    }
    const at = (t: [number, number] | null) => t !== null && t[0] === x && t[1] === y;
    info.bed = at(this.bedTile);
    info.chest = at(this.chestTile);
    const props = this.groundLayer.getTileAt(x, y)?.properties as Record<string, unknown> | undefined;
    info.water = !!props?.eau;
    info.cultivable = !!props?.cultivable;
    info.hurt = this.hurt;
    return info;
  }

  // ---------- feedback ----------

  /** A tool swing: a squash of the player and a burst on the target tile. */
  private swing(): void {
    const me = this.players.get(this.me);
    const facing = this.facing();
    if (!me || !facing) return;
    this.tweens.add({ targets: me.sprite, scaleX: 1.12, scaleY: 0.86, duration: 70, yoyo: true, ease: 'Quad.easeOut' });
    const base = this.pending ?? me.view;
    const tx = (base.x + DIR_STEP[facing][0]) * TILE + TILE / 2;
    const ty = (base.y + DIR_STEP[facing][1]) * TILE + TILE / 2;
    const [color] = TONE_COLORS[this.hint.tone];
    const ring = this.add.rectangle(tx, ty, 6, 6).setStrokeStyle(1, color, 1).setDepth(1e6 + 2);
    this.tweens.add({ targets: ring, width: TILE + 2, height: TILE + 2, alpha: 0, duration: 260, ease: 'Cubic.Out', onComplete: () => ring.destroy() });
  }

  /** A puff of dust behind a step. */
  private puff(x: number, y: number): void {
    const dot = this.add.circle(x, y, 2, 0xe6d1a0, 0.7).setDepth(y - 0.1);
    this.tweens.add({ targets: dot, scale: 2.2, alpha: 0, y: y - 2, duration: 300, ease: 'Quad.Out', onComplete: () => dot.destroy() });
  }

  // ---------- build mode ----------

  /** Opens a page of the notebook, or closes it when it is the one showing. */
  private openPage(page: Page): void {
    const open = page !== this.menu.page;
    this.closePanels();
    if (!open) return;
    this.hud.did('carnet');
    this.menu.show(page);
    if (page === 'sac') this.hud.showBag(true);
    if (page === 'construire') {
      this.hud.setBuilt(this.builtKinds());
      this.hud.showBuild(true, '');
      this.claimLayer.setVisible(true);
    }
    if (page === 'talents') {
      this.talents.show(true);
      this.pacer.reset();
    }
    if (page === 'villageois') {
      this.village.setWorkshop(this.builtKinds().has('atelier'));
      this.village.show(true);
    }
  }

  private pickBuilding(kind: string | undefined): void {
    if (!kind) return;
    const def = this.content.batiments[kind];
    if (def?.requiert && !this.builtKinds().has(def.requiert)) {
      this.hud.say(`Il faut d'abord : ${this.content.batiments[def.requiert]?.nom ?? def.requiert}.`);
      return;
    }
    this.building = this.building === kind ? '' : kind;
    this.hud.showBuild(true, this.building);
    this.claimLayer.setVisible(true);
    // On a phone the notebook hides the ground to build on: it steps aside.
    if (this.building && window.matchMedia('(max-width: 720px)').matches) {
      this.menu.show(null);
      this.hud.showBuild(false);
    }
  }

  private closePanels(): void {
    this.talents?.show(false);
    this.menu.show(null);
    this.hud.showBag(false);
    this.village?.show(false);
    this.village?.close();
    this.building = '';
    this.hud.showBuild(false, '');
    this.hud.showChest(false);
    this.cook?.show(false);
    this.claimLayer.setVisible(false);
    this.ghost.clear();
  }

  private builtKinds(): Set<string> {
    return new Set([...this.buildings.values()].map((b) => b.view.kind));
  }

  /** The footprint of the chosen building in front of the player. */
  private buildSpot(): { x: number; y: number; w: number; h: number } | null {
    const me = this.players.get(this.me);
    const def = this.content.batiments[this.building];
    if (!me || !def) return null;
    const tl = footprint(me.view.x, me.view.y, me.view.facing, def.largeur, def.hauteur);
    return { ...tl, w: def.largeur, h: def.hauteur };
  }

  /** A client-side guess of whether a tile can be built on; the server decides. */
  private tileFree(x: number, y: number): boolean {
    const w = this.groundLayer.layer.width;
    if (x < 0 || y < 0 || x >= w || y >= this.groundLayer.layer.height) return false;
    if (this.claim[y * w + x] !== '1') return false;
    if (this.groundLayer.getTileAt(x, y)?.properties?.bloquant) return false;
    const at = (t: [number, number] | null) => t !== null && t[0] === x && t[1] === y;
    if (at(this.bedTile) || at(this.chestTile) || this.plots.has(`${x},${y}`)) return false;
    if (this.resourceOn(x, y) || this.steles.has(`${x},${y}`)) return false;
    for (const b of this.buildings.values()) {
      if (x >= b.view.x && x < b.view.x + b.view.w && y >= b.view.y && y < b.view.y + b.view.h) return false;
    }
    for (const c of this.creatures.values()) if (c.view.x === x && c.view.y === y) return false;
    for (const p of this.players.values()) if (p.view.x === x && p.view.y === y) return false;
    return true;
  }

  private updateGhost(): void {
    this.ghost.clear();
    if (!this.building || this.building === DISMANTLE) return;
    const spot = this.buildSpot();
    if (!spot) return;
    for (const [x, y] of footprintTiles(spot.x, spot.y, spot.w, spot.h)) {
      const ok = this.tileFree(x, y);
      this.ghost.fillStyle(ok ? 0x9be36b : 0xd9694a, 0.35).fillRect(x * TILE, y * TILE, TILE, TILE);
      this.ghost.lineStyle(1, ok ? 0x9be36b : 0xd9694a, 0.9).strokeRect(x * TILE + 0.5, y * TILE + 0.5, TILE - 1, TILE - 1);
    }
  }

  private drawClaim(): void {
    const g = this.claimLayer;
    g.clear();
    const w = this.groundLayer.layer.width;
    g.fillStyle(0xf3d27a, 0.12);
    for (let i = 0; i < this.claim.length; i++) {
      if (this.claim[i] === '1') g.fillRect((i % w) * TILE, Math.floor(i / w) * TILE, TILE, TILE);
    }
    // The border, so the edge of the domain reads at a glance.
    g.lineStyle(1, 0xf3d27a, 0.7);
    const inside = (x: number, y: number) => x >= 0 && x < w && this.claim[y * w + x] === '1';
    for (let i = 0; i < this.claim.length; i++) {
      if (this.claim[i] !== '1') continue;
      const x = i % w;
      const y = Math.floor(i / w);
      const px = x * TILE;
      const py = y * TILE;
      if (!inside(x, y - 1)) g.lineBetween(px, py + 0.5, px + TILE, py + 0.5);
      if (!inside(x, y + 1)) g.lineBetween(px, py + TILE - 0.5, px + TILE, py + TILE - 0.5);
      if (!inside(x - 1, y)) g.lineBetween(px + 0.5, py, px + 0.5, py + TILE);
      if (!inside(x + 1, y)) g.lineBetween(px + TILE - 0.5, py, px + TILE - 0.5, py + TILE);
    }
  }

  private get content(): Content {
    return this.cache.json.get('contenu') as Content;
  }

  // ---------- hotbar ----------

  private pick(index: number): void {
    const slot = this.hud.hotbarSlots[index];
    if (!slot) return;
    if (this.selected && slot.item !== this.selected) this.hud.did('choisir');
    this.selected = slot.item;
    this.hud.select(slot.item);
  }

  private cycle(step: number): void {
    const slots = this.hud.hotbarSlots;
    const from = slots.findIndex((s) => s?.item === this.selected);
    // The next slot that holds something.
    for (let n = 1; n <= slots.length; n++) {
      const i = (from + step * n + slots.length * 2) % slots.length;
      if (slots[i]) return this.pick(i);
    }
  }

  /** Keep a valid selection when the bag changes (e.g. the last seed sown). */
  private keepSelection(): void {
    const slots = this.hud.hotbarSlots;
    if (!slots.some((s) => s?.item === this.selected) && slots.length > 0) this.pick(0);
  }

  // ---------- server messages ----------

  private onMessage(msg: ServerMessage): void {
    switch (msg.t) {
      case 'welcome':
        this.reset();
        this.me = msg.you;
        this.welcomed = false;
        msg.resources.forEach((r) => this.upsertResource(r));
        this.welcomed = true;
        msg.plots.forEach((p) => this.upsertPlot(p));
        msg.players.forEach((p) => this.upsertPlayer(p));
        this.clock.set(msg.clock, this.time.now);
        this.hud.setTools(msg.tools);
        this.hud.setInventory(msg.inventory ?? {});
        this.bag = msg.inventory ?? {};
        this.tools = msg.tools;
        this.village.setBag(msg.inventory ?? {}, msg.tools);
        this.cook.setBag(msg.inventory ?? {});
        (msg.villagers ?? []).forEach((v) => this.upsertVillager(v));
        this.village.setBonds(msg.bonds ?? []);
        this.hud.setStats(msg.stats);
        this.cook.setMeal(msg.stats.meal ?? '');
        this.meal = msg.stats.meal ?? '';
        this.hurt = msg.stats.hp < msg.stats.maxHp;
        this.mist?.field.load(msg.explored);
        this.mist?.invalidate();
        msg.creatures.forEach((c) => this.upsertCreature(c));
        msg.buildings.forEach((b) => this.upsertBuilding(b));
        this.claim = msg.claim;
        this.drawClaim();
        this.setTurn(msg.turn);
        this.setProgress(msg.progress);
        this.cards = msg.cards ?? [];
        this.hud.setCards(this.cards);
        this.keepSelection();
        break;
      case 'cards':
        this.cards = msg.cards;
        this.hud.setCards(this.cards);
        break;
      case 'mimic':
        this.showMimic(msg.id, msg.x, msg.y);
        break;
      case 'progress':
        this.setProgress(msg.progress);
        break;
      case 'player':
        this.upsertPlayer(msg.player);
        break;
      case 'player_left':
        this.removePlayer(msg.id);
        break;
      case 'resource':
        this.upsertResource(msg.resource);
        break;
      case 'plot':
        this.upsertPlot(msg.plot);
        break;
      case 'plots':
        this.replacePlots(msg.plots);
        break;
      case 'inventory':
        this.hud.setInventory(msg.items);
        this.bag = msg.items;
        this.village.setBag(msg.items, this.tools);
        this.cook.setBag(msg.items);
        this.keepSelection();
        break;
      case 'clock':
        this.clock.set(msg.clock, this.time.now);
        break;
      case 'stats':
        this.hud.setStats(msg.stats);
        this.cook.setMeal(msg.stats.meal ?? '');
        this.meal = msg.stats.meal ?? '';
        this.hurt = msg.stats.hp < msg.stats.maxHp;
        break;
      case 'notice':
        if (msg.code === 'workshop') {
          if (!this.hud.buildOpen) this.openPage('construire');
          break;
        }
        if (msg.code === 'cooking') {
          if (!this.cook.open) {
            this.closePanels();
            this.cook.show(true);
          }
          break;
        }
        if (msg.code === 'lore') {
          this.hud.say(`La stèle dit : « ${msg.arg ?? ''} »`, 7000);
          break;
        }
        this.hud.say(this.noticeText(msg), ['fainted', 'ko', 'wave', 'tamed', 'level_up'].includes(msg.code) ? 4500 : 2600);
        if (msg.code === 'ko') this.cameras.main.flash(600, 120, 20, 20);
        if (msg.code === 'level_up' || msg.code === 'tamed') this.cameras.main.flash(400, 90, 80, 30);
        break;
      case 'creature':
        this.upsertCreature(msg.creature);
        break;
      case 'villager':
        this.upsertVillager(msg.villager);
        break;
      case 'bonds':
        this.village.setBonds(msg.bonds);
        break;
      case 'dialogue':
        this.closePanels();
        this.pacer.reset();
        // A gift from the panel, or the item in hand when E was pressed.
        this.village.say(msg, this.lastGift || (['adore', 'aime', 'neutre', 'deteste'].includes(msg.mood) ? this.selected : undefined));
        this.lastGift = '';
        break;
      case 'creature_gone':
        if (msg.how === 'capture' || msg.how === 'rappel') this.poof(msg.id, msg.how === 'capture');
        this.removeCreature(msg.id, msg.how === 'mort');
        break;
      case 'building':
        this.upsertBuilding(msg.building);
        if (this.hud.buildOpen) this.hud.setBuilt(this.builtKinds());
        this.village.setWorkshop(this.builtKinds().has('atelier'));
        break;
      case 'building_gone':
        this.removeBuilding(msg.id);
        if (this.hud.buildOpen) this.hud.setBuilt(this.builtKinds());
        break;
      case 'claim':
        this.claim = msg.claim;
        this.drawClaim();
        break;
      case 'chest':
        if (msg.open || this.hud.chestOpen) {
          this.closePanels();
          this.hud.showChest(true, msg.items);
        }
        break;
      case 'turn':
        this.setTurn(msg.turn);
        break;
      case 'hit':
        this.showHit(msg);
        break;
      case 'ack':
        this.pacer.acked(msg.seq);
        if (!msg.ok && msg.seq === this.moveSeq) {
          // A wall only turns the player (the server says so); anything else undoes the turn too.
          if (msg.reason !== 'blocked') this.localFacing = null;
          this.undoPrediction();
        }
        if (!msg.ok && msg.seq === this.routeSeq) this.route = null;
        if (!msg.ok && msg.reason && REASONS[msg.reason]) this.hud.say(REASONS[msg.reason]);
        break;
      case 'error':
        console.warn('server error:', msg.message);
        break;
    }
    this.hud.setConnection('online', this.players.size);
  }

  private reset(): void {
    this.pacer.reset();
    this.route = null;
    this.pending = null;
    this.localFacing = null;
    this.dirs.clear();
    this.players.forEach((p) => {
      p.sprite.destroy();
      p.label.destroy();
    });
    this.players.clear();
    this.resources.forEach((r) => r.sprite.destroy());
    this.resources.clear();
    this.lanterns.forEach((g) => g.destroy());
    this.lanterns.clear();
    this.resourceAt.clear();
    this.replacePlots([]);
    [...this.creatures.keys()].forEach((id) => this.removeCreature(id, false));
    [...this.buildings.keys()].forEach((id) => this.removeBuilding(id));
    this.villagers.forEach((v) => {
      v.sprite.destroy();
      v.label.destroy();
    });
    this.villagers.clear();
  }

  private setProgress(p: { level: number; xp: number; levelXp: number; nextXp: number; points: number; talents: string[] } | undefined): void {
    if (!p) return;
    this.hud.setProgress(p);
    this.menu.setBadge('talents', p.points);
    this.talents.setProgress(p);
  }

  private noticeText(msg: NoticeMsg): string {
    const creature = this.content.creatures[msg.arg ?? '']?.nom ?? 'La créature';
    const lower = creature.toLowerCase();
    const villager = this.content.villageois?.[msg.arg ?? '']?.nom ?? 'Quelqu’un';
    switch (msg.code) {
      case 'level_up':
        return `Niveau ${msg.arg} ! Un point de talent à placer (T).`;
      case 'fed': {
        const c = this.facedCreature();
        if (c) this.hearts(c.sprite.x, c.sprite.y, 3);
        return `${creature} mange dans ta main.`;
      }
      case 'not_hungry':
        return `${creature} n'a plus faim pour l'instant. Reviens dans une heure de jeu.`;
      case 'taming_step': {
        const c = this.tamingCreature(msg.arg ?? '');
        if (c) this.hearts(c.sprite.x, c.sprite.y, 3);
        const next = c ? tamingCard(c.view, this.tamingContext())?.hint : '';
        return `${creature} : une étape de plus ! ${next ?? ''}`.trim();
      }
      case 'taming_wait': {
        const c = this.facedCreature();
        const next = c ? tamingCard(c.view, this.tamingContext())?.steps.find((s) => s.state === 'now')?.text : '';
        return next ? `Pas maintenant. ${creature} attend : ${next.toLowerCase()}.` : `${creature} n'en veut pas pour l'instant.`;
      }
      case 'taming_taken':
        return `${msg.arg || 'Quelqu’un'} est déjà en train de l’apprivoiser.`;
      case 'tamed': {
        const c = this.tamingCreature(msg.arg ?? '');
        if (c) this.hearts(c.sprite.x, c.sprite.y, 9);
      }
        return `${creature} est prête ! E face à elle : la capturer dans une carte.`;
      case 'captured':
        return `${creature} capturée dans une carte ! Maj + son numéro pour l'invoquer.`;
      case 'cards_full':
        return `Tes cartes sont pleines : relâches-en une (clic droit sur la carte) pour faire de la place.`;
      case 'summoned':
        return `${creature} t'accompagne.`;
      case 'recalled':
        return `${creature} retourne dans sa carte.`;
      case 'released':
        return `${creature} retourne à la nature.`;
      case 'installed':
        return `${creature} s'installe dans son abri.`;
      case 'needs_habitat': {
        const b = this.content.batiments[msg.arg ?? '']?.nom ?? msg.arg;
        return `${b} est déjà occupé : il en faut un libre.`;
      }
      case 'submissive':
        return `${creature} se rend. Ne la frappe plus : regarde sa fiche pour la suite.`;
      case 'pet_tired':
        return `${creature} est à bout de forces et se repose jusqu'à demain.`;
      case 'produce':
        return `${this.content.objets[msg.arg ?? ''] ?? msg.arg} récupéré.`;
      case 'scared':
        return `Tu as frappé ${lower} : elle a tout oublié, il faut recommencer.`;
      case 'villager_arrived':
        return this.content.villageois?.[msg.arg ?? '']?.texteArrivee ?? `${villager} s'installe dans la vallée.`;
      case 'couple':
        return `${villager} et toi, c'est officiel ! (R pour voir où vous en êtes)`;
      case 'engaged':
        return `Fiançailles avec ${villager} ! Le mariage aura lieu dans ${this.content.romance?.joursAvantMariage ?? 3} jours.`;
      case 'wedding':
        return `Mariage de ${villager} aujourd'hui ! Les cloches sonnent dans toute la vallée.`;
      case 'spouse_help': {
        const help: Record<string, string> = {
          arroser: 'a arrosé tes cultures',
          reparer: 'a réparé tes clôtures',
          nourrir: 'a nourri tes créatures',
        };
        return `${villager} ${help[this.content.villageois?.[msg.arg ?? '']?.aide ?? ''] ?? 'a aidé au domaine'} ce matin.`;
      }
      case 'crafted':
        return `${this.content.objets[msg.arg ?? ''] ?? msg.arg} fabriqué.`;
      case 'cooked':
        return `${this.content.objets[msg.arg ?? ''] ?? msg.arg} : c'est prêt ! En main, E pour le manger.`;
      case 'ate': {
        const dish = this.content.cuisine?.[msg.arg ?? ''];
        return `${this.content.objets[msg.arg ?? ''] ?? msg.arg}. ${dish?.description ?? ''} Jusqu'au matin.`;
      }
    }
    return NOTICES[msg.code] ?? msg.code;
  }

  private setTurn(turn: TurnView): void {
    const entering = turn.engaged && !this.turn.engaged;
    this.turn = turn;
    this.hud.setTurn(turn);
    if (entering) this.pacer.reset();
  }

  // ---------- villagers ----------

  private upsertVillager(view: VillagerView): void {
    const x = view.x * TILE + TILE / 2;
    const y = view.y * TILE + TILE / 2;
    const name = this.content.villageois?.[view.id]?.nom ?? view.id;
    let v = this.villagers.get(view.id);
    if (!v) {
      const sprite = this.add.sprite(x, y, 'entities', VILLAGER_FRAMES[view.id] ?? PLAYER_FRAMES.down).setAlpha(0);
      this.tweens.add({ targets: sprite, alpha: 1, duration: 500 });
      const label = this.add
        .text(x, y - 11, name, {
          fontFamily: LABEL_FONT,
          fontSize: '8px',
          color: '#f6c6d0',
          stroke: '#1d2b1f',
          strokeThickness: 2,
          resolution: 4,
        })
        .setOrigin(0.5, 1)
        .setDepth(3e6);
      v = { view, sprite, label };
      this.villagers.set(view.id, v);
    } else if (v.view.x !== view.x || v.view.y !== view.y) {
      this.tweens.killTweensOf([v.sprite, v.label]);
      const far = Math.abs(view.x - v.view.x) + Math.abs(view.y - v.view.y) > 1;
      if (far) {
        v.sprite.setPosition(x, y);
        v.label.setPosition(x, y - 11);
      } else {
        this.tweens.add({ targets: v.sprite, x, y, duration: STEP_MS * 3, ease: 'Sine.easeInOut' });
        this.tweens.add({ targets: v.label, x, y: y - 11, duration: STEP_MS * 3, ease: 'Sine.easeInOut' });
      }
    }
    v.view = view;
    v.label.setText(view.spouse ? `${name} ♥` : name);
    v.sprite.setFlipX(view.facing === 'left').setDepth(y + 0.45);
  }

  // ---------- creatures ----------

  private upsertCreature(view: CreatureView): void {
    const frames = CREATURE_FRAMES[view.kind] ?? [24, 24];
    const x = view.x * TILE + TILE / 2;
    const y = view.y * TILE + TILE / 2;
    let c = this.creatures.get(view.id);
    if (!c) {
      const sprite = this.add.sprite(x, y, 'entities', frames[0]).setAlpha(0);
      this.tweens.add({ targets: sprite, alpha: 1, duration: 300 });
      const tag = this.add.image(x, y - 9, 'heart').setOrigin(0.5, 1).setDepth(3e6).setVisible(false);
      const alert = this.add
        .text(x, y - 9, '', { fontFamily: LABEL_FONT, fontSize: '12px', color: '#ffd23f', stroke: '#2a1a0e', strokeThickness: 3, resolution: 4 })
        .setOrigin(0.5, 1)
        .setDepth(3e6 + 1);
      c = { view, sprite, bar: this.add.graphics().setDepth(3e6), warn: [], tag, alert };
      if (view.kind === 'hibou-lanterne') {
        c.glow = this.add.image(x, y, 'glow').setDepth(2e6 + 0.5).setBlendMode(Phaser.BlendModes.ADD).setAlpha(0);
      }
      this.creatures.set(view.id, c);
    } else if (c.view.x !== view.x || c.view.y !== view.y) {
      this.tweens.killTweensOf(c.sprite);
      const far = Math.abs(view.x - c.view.x) + Math.abs(view.y - c.view.y) > 1;
      if (far) c.sprite.setPosition(x, y);
      else this.tweens.add({ targets: c.sprite, x, y, duration: STEP_MS, ease: 'Linear' });
    }
    const was = c.view.alert;
    c.view = view;
    this.showAlert(c, was);
    c.sprite
      .setFrame(view.burrowed || view.submissive ? frames[1] : frames[0])
      .setFlipX(view.facing === 'left')
      .setDepth(y + 0.4)
      .setAlpha(view.resting ? 0.6 : 1)
      .setTint(view.stunned ? 0xb0b0ff : view.submissive ? 0xd8d0b0 : 0xffffff);
    // Health bar once hurt, and the trust gauge of a wild creature being won over.
    c.bar.clear();
    const w = 12;
    // A creature that must give in first shows its health, with a notch where it does.
    const below = view.owner || view.submissive ? 0 : submitBelow(view, this.content);
    if (view.hp < view.maxHp || below > 0) {
      c.bar.fillStyle(0x1d1d1d, 0.8).fillRect(x - w / 2, y - 10, w, 2);
      c.bar.fillStyle(view.owner ? 0x8cc063 : 0xd2564a, 1).fillRect(x - w / 2, y - 10, (w * view.hp) / view.maxHp, 2);
      if (below > 0) c.bar.fillStyle(0xfff4d6, 1).fillRect(x - w / 2 + Math.round((w * below) / view.maxHp), y - 11, 1, 4);
    }
    // A wild creature that can be won over shows its taming steps as pips, with a little heart.
    const steps = view.owner ? 0 : stepsOf(view.kind, this.content).length;
    if (steps > 0) {
      const done = view.step ?? 0;
      const pip = 3;
      const left = x - (steps * (pip + 1)) / 2 + 2;
      for (let i = 0; i < steps; i++) {
        c.bar.fillStyle(0x1d1d1d, 0.8).fillRect(left + i * (pip + 1), y + 8, pip, 3);
        if (i < done) c.bar.fillStyle(0xf06d8a, 1).fillRect(left + i * (pip + 1), y + 8, pip, 3);
      }
      const hx = left - 6;
      c.bar
        .fillStyle(done >= steps ? 0xffd23f : done > 0 ? 0xf06d8a : 0x8a6a6a, 1)
        .fillRect(hx, y + 8, 2, 2)
        .fillRect(hx + 2, y + 8, 2, 2)
        .fillRect(hx + 1, y + 9, 2, 2);
    }
    c.tag
      .setVisible(!!view.owner)
      .setTint(view.owner === this.me ? 0xffffff : 0xa0a0a0)
      .setAlpha(view.resting ? 0.4 : 1);
    // The tiles its next blow will hit, in red.
    c.warn.forEach((r) => r.destroy());
    c.warn = (view.warn ?? []).map((t) => {
      const r = this.add
        .rectangle(t.x * TILE + TILE / 2, t.y * TILE + TILE / 2, TILE - 1, TILE - 1, 0xe0442f, 0.38)
        .setStrokeStyle(1, 0xff7a5c, 0.9)
        .setDepth(0.9);
      this.tweens.add({ targets: r, alpha: 0.55, duration: 380, yoyo: true, repeat: -1 });
      return r;
    });
  }

  /** "!" pops up when a creature spots someone, "?" while it looks for them. */
  private showAlert(c: CreatureSprite, was: string | undefined): void {
    const now = c.view.alert;
    const text = now === 'vu' ? '!' : now === 'cherche' ? '?' : '';
    c.alert.setText(text).setColor(now === 'vu' ? '#ff6a4d' : '#ffd23f');
    if (now && now !== was) {
      this.tweens.killTweensOf(c.alert);
      c.alert.setScale(0.2).setAlpha(1);
      this.tweens.add({ targets: c.alert, scale: 1, duration: 220, ease: 'Back.Out' });
    }
  }

  /** Little hearts rising from a creature that was fed (many when it is tamed). */
  private hearts(x: number, y: number, n: number): void {
    for (let i = 0; i < n; i++) {
      const h = this.add.image(x + (Math.random() * 10 - 5), y - 4, 'heart').setDepth(3e6 + 2).setTint(0xf06d8a);
      this.tweens.add({
        targets: h,
        y: y - 18 - Math.random() * 10,
        x: h.x + (Math.random() * 8 - 4),
        alpha: 0,
        delay: i * 90,
        duration: 900,
        ease: 'Sine.Out',
        onComplete: () => h.destroy(),
      });
    }
  }

  /** The creature on the tile the player faces, if any. */
  private facedCreature(): CreatureSprite | undefined {
    const me = this.players.get(this.me);
    const facing = this.facing();
    if (!me || !facing) return undefined;
    const base = this.pending ?? me.view;
    const tx = base.x + DIR_STEP[facing][0];
    const ty = base.y + DIR_STEP[facing][1];
    for (const c of this.creatures.values()) if (c.view.x === tx && c.view.y === ty) return c;
    return undefined;
  }

  /** The creature the taming card is about: the one faced, else a tamable one close by. */
  private cardCreature(): CreatureSprite | undefined {
    const faced = this.facedCreature();
    if (faced && tamable(faced.view.kind, this.content)) return faced;
    const me = this.players.get(this.me);
    if (!me) return undefined;
    let best: CreatureSprite | undefined;
    let bestD = 3;
    for (const c of this.creatures.values()) {
      if (!tamable(c.view.kind, this.content) || (c.view.owner && c.view.owner !== this.me)) continue;
      if (c.view.owner === this.me) continue; // your own: only when you face it
      const d = Math.max(Math.abs(c.view.x - me.view.x), Math.abs(c.view.y - me.view.y));
      if (d < bestD) [best, bestD] = [c, d];
    }
    return best;
  }

  private tamingContext(): TamingContext {
    return {
      me: this.me,
      bag: this.bag,
      selected: this.selected,
      content: this.content,
      buildings: [...this.buildings.values()].map((b) => b.view),
      creatures: [...this.creatures.values()].map((x) => x.view),
      cards: this.cards,
    };
  }

  private updateTamingCard(): void {
    const c = this.cardCreature();
    this.hud.setTamingCard(c ? tamingCard(c.view, this.tamingContext()) : null, !!c && c === this.facedCreature());
  }

  /** The creature of that kind the player is taming, the faced one first. */
  private tamingCreature(kind: string): CreatureSprite | undefined {
    const faced = this.facedCreature();
    if (faced?.view.kind === kind) return faced;
    for (const c of this.creatures.values()) if (c.view.kind === kind && c.view.tamer === this.me) return c;
    return undefined;
  }

  /** A summoned creature copied its player: it springs and a little star bursts on the tile. */
  private showMimic(id: number, tx: number, ty: number): void {
    const c = this.creatures.get(id);
    const x = tx * TILE + TILE / 2;
    const y = ty * TILE + TILE / 2;
    if (c) this.tweens.add({ targets: c.sprite, scaleY: 0.8, scaleX: 1.15, duration: 90, yoyo: true });
    for (let i = 0; i < 6; i++) {
      const a = (i / 6) * Math.PI * 2;
      const s = this.add.image(x, y, 'heart').setDepth(3e6 + 2).setTint(0xffd23f).setScale(0.6);
      this.tweens.add({
        targets: s,
        x: x + Math.cos(a) * 9,
        y: y + Math.sin(a) * 9 - 3,
        alpha: 0,
        duration: 420,
        ease: 'Sine.Out',
        onComplete: () => s.destroy(),
      });
    }
  }

  /** A creature going into its card (or out of sight into it): a swirl of light. */
  private poof(id: number, captured: boolean): void {
    const c = this.creatures.get(id);
    if (!c) return;
    const { x, y } = c.sprite;
    if (captured) this.hearts(x, y, 6);
    const ring = this.add.circle(x, y, 3, 0xfff4c8, 0.9).setDepth(3e6 + 2).setStrokeStyle(1, 0xffd23f);
    this.tweens.add({ targets: ring, radius: 11, alpha: 0, duration: 380, ease: 'Sine.Out', onComplete: () => ring.destroy() });
  }

  private removeCreature(id: number, killed: boolean): void {
    const c = this.creatures.get(id);
    if (!c) return;
    this.creatures.delete(id);
    c.bar.destroy();
    c.tag.destroy();
    c.alert.destroy();
    c.glow?.destroy();
    c.warn.forEach((r) => r.destroy());
    this.tweens.killTweensOf(c.sprite);
    this.tweens.add({
      targets: c.sprite,
      alpha: 0,
      scale: killed ? 1.5 : 0.6,
      duration: killed ? 260 : 500,
      onComplete: () => c.sprite.destroy(),
    });
  }

  private showHit(hit: HitMsg): void {
    const x = hit.x * TILE + TILE / 2;
    const y = hit.y * TILE;
    const color = hit.target === 'player' ? '#ff8a73' : hit.amount === 0 ? '#bdbdbd' : '#fff4d6';
    const text = this.add
      .text(x, y, hit.dodged ? 'esquive' : hit.amount === 0 ? 'paré' : `-${hit.amount}`, {
        fontFamily: LABEL_FONT,
        fontSize: '10px',
        color,
        stroke: '#1d1d1d',
        strokeThickness: 2,
        resolution: 4,
      })
      .setOrigin(0.5, 1)
      .setDepth(3e6 + 1);
    this.tweens.add({ targets: text, y: y - 10, alpha: 0, duration: 750, ease: 'Cubic.Out', onComplete: () => text.destroy() });
    if (hit.target === 'player' && hit.id === this.me) {
      this.cameras.main.shake(140, 0.004);
    }
    if (hit.target === 'creature') {
      const c = this.creatures.get(Number(hit.id));
      if (c) {
        c.sprite.setTintFill(0xffffff);
        this.time.delayedCall(90, () => c.sprite.active && c.sprite.clearTint());
      }
    }
  }

  // ---------- buildings ----------

  private upsertBuilding(view: BuildingView): void {
    const frames = BUILDING_FRAMES[view.kind] ?? [];
    let b = this.buildings.get(view.id);
    if (!b) {
      const parts = footprintTiles(view.x, view.y, view.w, view.h).map(([tx, ty], i) => {
        const px = tx * TILE + TILE / 2;
        const py = ty * TILE + TILE / 2;
        return this.add.image(px, py, 'entities', frames[i] ?? frames[0] ?? 0).setDepth(py);
      });
      const label = this.add
        .text((view.x + view.w / 2) * TILE, view.y * TILE - 1, '', {
          fontFamily: LABEL_FONT,
          fontSize: '8px',
          color: '#f3ead2',
          stroke: '#1d2b1f',
          strokeThickness: 2,
          resolution: 4,
        })
        .setOrigin(0.5, 1)
        .setDepth(3e6);
      b = { view, parts, label };
      this.buildings.set(view.id, b);
      parts.forEach((p) => p.setScale(0.6));
      this.tweens.add({ targets: parts, scale: 1, duration: 220, ease: 'Back.Out' });
    } else if ((view.hp ?? 0) < (b.view.hp ?? 0)) {
      b.parts.forEach((p) => p.setTint(0xff9a8a));
      this.time.delayedCall(120, () => b?.parts.forEach((p) => p.active && p.clearTint()));
    }
    b.view = view;
    b.label.setText(
      view.kind === 'sechoir'
        ? view.ready
          ? `${view.ready} rations prêtes`
          : view.load
            ? `Séchage : ${view.load}`
            : ''
        : view.kind === 'enclos' && view.ready
          ? `${view.ready} lait`
          : '',
    );
  }

  private removeBuilding(id: number): void {
    const b = this.buildings.get(id);
    if (!b) return;
    this.buildings.delete(id);
    b.label.destroy();
    this.tweens.add({ targets: b.parts, alpha: 0, duration: 200, onComplete: () => b.parts.forEach((p) => p.destroy()) });
  }

  private upsertPlayer(view: PlayerView): void {
    const x = view.x * TILE + TILE / 2;
    const y = view.y * TILE + TILE / 2;
    let p = this.players.get(view.id);
    if (!p) {
      const sprite = this.add.sprite(x, y, 'entities', PLAYER_FRAMES[view.facing]);
      const label = this.add
        .text(x, y - 11, view.name, {
          fontFamily: LABEL_FONT,
          fontSize: '8px',
          color: view.id === this.me ? '#f3d27a' : '#f3ead2',
          stroke: '#1d2b1f',
          strokeThickness: 2,
          resolution: 4,
        })
        .setOrigin(0.5, 1)
        .setDepth(3e6);
      p = { view, sprite, label };
      this.players.set(view.id, p);
      // One's own name is known: it would only hide the tile ahead.
      if (view.id === this.me) label.setVisible(false);
      if (view.id === this.me) this.cameras.main.startFollow(sprite, true, 0.2, 0.2);
    } else if (view.id === this.me && this.pending && this.pending.x === view.x && this.pending.y === view.y) {
      // The step the screen already shows: nothing to redo.
      this.pending = null;
      p.view = view;
    } else if (view.id === this.me && this.pending && view.x === p.view.x && view.y === p.view.y) {
      // News from before the step (a hit, a turn): keep the step on screen.
      p.view = view;
    } else {
      const dist = Math.abs(view.x - p.view.x) + Math.abs(view.y - p.view.y);
      this.tweens.killTweensOf([p.sprite, p.label]);
      p.sprite.setScale(1);
      if (view.id === this.me) this.pending = null;
      if (dist === 1) {
        this.tweens.add({ targets: p.sprite, x, y, duration: STEP_MS, ease: 'Linear' });
        this.tweens.add({ targets: p.label, x, y: y - 11, duration: STEP_MS, ease: 'Linear' });
      } else {
        p.sprite.setPosition(x, y);
        p.label.setPosition(x, y - 11);
      }
      p.view = view;
    }
    if (view.id === this.me) {
      this.localFacing = null;
      p.label.setVisible(!!view.sleeping); // one's own name only says one is asleep
    }
    p.label.setText(view.sleeping ? `${view.name} · zZ` : view.name);
    p.sprite.setFrame(PLAYER_FRAMES[view.facing]).setDepth(y + 0.5).setAlpha(view.sleeping ? 0.75 : 1);
  }

  private removePlayer(id: string): void {
    const p = this.players.get(id);
    if (!p) return;
    p.sprite.destroy();
    p.label.destroy();
    this.players.delete(id);
  }

  /** The resource node standing on a tile, if any. */
  private resourceOn(x: number, y: number): ResourceView | undefined {
    const id = this.resourceAt.get(`${x},${y}`);
    return id === undefined ? undefined : this.resources.get(id)?.view;
  }

  private upsertResource(view: ResourceView): void {
    const frame = natureFrame(view);
    if (frame === undefined) return;
    const key = `${view.x},${view.y}`;
    if (view.removed) {
      const gone = this.resources.get(view.id);
      if (gone) {
        this.resources.delete(view.id);
        this.faded.delete(gone.sprite);
        if (this.resourceAt.get(key) === view.id) this.resourceAt.delete(key);
        this.tweens.add({ targets: gone.sprite, alpha: 0, scale: 0.5, duration: 250, onComplete: () => gone.sprite.destroy() });
        if (gone.shadow) this.tweens.add({ targets: gone.shadow, alpha: 0, duration: 250, onComplete: () => gone.shadow?.destroy() });
      }
      return;
    }
    const x = view.x * TILE + TILE / 2;
    const depth = view.y * TILE + TILE / 2;
    // Big trees stand on their trunk's foot, near the bottom of the tile.
    const big = treeFrame(view);
    const y = big === undefined ? depth : view.y * TILE + TILE - 2;
    const existing = this.resources.get(view.id);
    const sprite = existing?.sprite ?? this.add.sprite(x, y, 'entities').setDepth(depth);
    if (big === undefined) {
      sprite.setTexture('entities', frame).setOrigin(0.5, 0.5);
    } else {
      sprite.setTexture('trees', big).setOrigin(TREE_FOOT.x / TREE_FOOT.w, TREE_FOOT.y / TREE_FOOT.h);
    }
    sprite.setPosition(x, y);
    if (big === undefined) this.faded.delete(sprite);
    if (existing && !view.depleted && view.hits < existing.view.hits) {
      // A strike that did not finish it: a little shake.
      this.tweens.killTweensOf(sprite);
      sprite.x = x;
      this.tweens.add({ targets: sprite, x: x + 1.5, duration: 40, yoyo: true, repeat: 1 });
    }
    if (existing && view.depleted && !existing.view.depleted) {
      this.tweens.killTweensOf(sprite);
      sprite.setPosition(x, y).setAlpha(0.4).setScale(1);
      this.tweens.add({ targets: sprite, alpha: 1, duration: 250 });
    }
    const grew = existing ? (existing.view.depleted && !view.depleted) || view.stage > existing.view.stage : this.welcomed;
    if (grew) {
      // A new stage, or a seedling coming up: it springs up from the ground.
      this.tweens.killTweensOf(sprite);
      sprite.setPosition(x, y).setScale(0.6, 0.3).setAlpha(1);
      this.tweens.add({ targets: sprite, scaleX: 1, scaleY: 1, duration: 420, ease: 'Back.Out' });
    }
    // Its shadow on the ground, thrown a little to the south-east.
    let shadow = existing?.shadow;
    const size = shadowSize(view);
    if (size) {
      shadow ??= this.scenery.shadow(0, 0, 1, 1);
      shadow.setPosition(x + size[0] / 10, view.y * TILE + TILE - 3).setDisplaySize(size[0], size[1]);
    } else {
      shadow?.destroy();
      shadow = undefined;
    }
    this.resources.set(view.id, { view, sprite, shadow });
    this.resourceAt.set(key, view.id);
    this.lanternGlow(view);
  }

  /** A grown lanterne des brumes glimmers, even through the mist. */
  private lanternGlow(view: ResourceView): void {
    const lit = view.kind === LANTERN && !view.removed && !view.depleted && view.stage >= 1;
    const glow = this.lanterns.get(view.id);
    if (!lit) {
      glow?.destroy();
      this.lanterns.delete(view.id);
      return;
    }
    if (glow) return;
    const g = this.add
      .image(view.x * TILE + TILE / 2, view.y * TILE + TILE / 2 + 2, 'glow-mist')
      .setDepth(2e6 + 0.4)
      .setScale(0.7)
      .setBlendMode(Phaser.BlendModes.ADD);
    g.setData('phase', (view.id * 0.73) % (Math.PI * 2));
    this.lanterns.set(view.id, g);
  }

  /**
   * The mist: what the player sees through it now and has seen before, the
   * creatures it hides, and the lanterns that glimmer in it.
   */
  private updateMist(time: number, delta: number): void {
    const dark = this.night.alpha;
    for (const g of this.lanterns.values()) {
      const pulse = 0.5 + 0.5 * Math.sin(time / 900 + (g.getData('phase') as number));
      g.setAlpha(Math.min(1, 0.15 + dark * 1.1 + pulse * 0.15));
    }
    const me = this.players.get(this.me)?.sprite;
    if (me) {
      const place = this.places.enter(Math.floor(me.x / TILE), Math.floor(me.y / TILE), time);
      if (place) this.hud.say(place, 3000);
    }
    if (!this.mist || !me) return;
    const r = mistSight(this.content, this.meal, this.talents.mods);
    if (this.mist.field.explore(Math.floor(me.x / TILE), Math.floor(me.y / TILE), r)) this.mist.invalidate();
    this.mist.update(delta, me.x, me.y, r);
  }

  /** Whether the mist hides tile (x, y) from the player now. */
  private hiddenByMist(x: number, y: number): boolean {
    const me = this.players.get(this.me)?.sprite;
    if (!this.mist || !me) return false;
    const r = mistSight(this.content, this.meal, this.talents.mods);
    return !this.mist.field.visible(x, y, Math.floor(me.x / TILE), Math.floor(me.y / TILE), r);
  }

  /** Crowns between the camera and the player fade, so nobody is lost behind leaves. */
  private fadeCrowns(): void {
    const me = this.players.get(this.me)?.sprite;
    const near = new Set<Phaser.GameObjects.Image | Phaser.GameObjects.Sprite>();
    if (me) {
      const px = me.x;
      const py = me.y - 4;
      const tx = Math.floor(me.x / TILE);
      const ty = Math.floor(me.y / TILE);
      for (let dy = 1; dy <= 4; dy++) {
        for (let dx = -2; dx <= 2; dx++) {
          const r = this.resources.get(this.resourceAt.get(`${tx + dx},${ty + dy}`) ?? -1);
          if (!r || r.sprite.texture.key !== 'trees') continue;
          const b = r.sprite.getBounds();
          if (px > b.left + 4 && px < b.right - 4 && py > b.top + 2 && py < b.bottom - 14) near.add(r.sprite);
        }
      }
      for (const t of this.scenery.talls) {
        if (t.sprite.depth > me.depth && t.crown.contains(px, py)) near.add(t.sprite);
      }
    }
    for (const s of near) this.faded.add(s);
    for (const s of this.faded) {
      const want = near.has(s) ? 0.5 : 1;
      s.alpha += (want - s.alpha) * 0.18;
      if (want === 1 && s.alpha > 0.98) {
        s.alpha = 1;
        this.faded.delete(s);
      }
    }
  }

  // ---------- plots ----------

  private replacePlots(views: PlotView[]): void {
    const keep = new Set(views.map((v) => `${v.x},${v.y}`));
    for (const [key, p] of this.plots) {
      if (!keep.has(key)) {
        p.soil.destroy();
        p.plant.destroy();
        this.plots.delete(key);
      }
    }
    views.forEach((v) => this.upsertPlot(v));
  }

  private upsertPlot(view: PlotView): void {
    const key = `${view.x},${view.y}`;
    let p = this.plots.get(key);
    if (!view.state) {
      p?.soil.destroy();
      p?.plant.destroy();
      this.plots.delete(key);
      return;
    }
    const x = view.x * TILE + TILE / 2;
    const y = view.y * TILE + TILE / 2;
    if (!p) {
      p = {
        view,
        soil: this.add.image(x, y, 'entities', F_SOIL_DRY).setDepth(0.5),
        plant: this.add.image(x, y, 'entities', STAGE_FRAMES.seed).setDepth(y - 2),
      };
      this.plots.set(key, p);
    }
    const grew = (view.growth ?? 0) > (p.view.growth ?? 0);
    p.view = view;
    p.soil.setVisible(view.state !== 'friche').setFrame(view.watered ? F_SOIL_WET : F_SOIL_DRY);
    const frame = this.plantFrame(view);
    p.plant.setVisible(frame !== null);
    if (frame !== null) p.plant.setFrame(frame);
    if (grew) {
      p.plant.setScale(0.8);
      this.tweens.add({ targets: p.plant, scale: 1, duration: 300, ease: 'Back.Out' });
    }
  }

  private plantFrame(view: PlotView): number | null {
    switch (view.state) {
      case 'friche':
        return F_WEEDS;
      case 'fane':
        return F_WITHERED;
      case 'culture': {
        const stage = cropStage(view.growth ?? 0, view.days ?? 1);
        return stage === 'ripe' ? (RIPE_FRAMES[view.crop ?? ''] ?? STAGE_FRAMES.young) : STAGE_FRAMES[stage];
      }
      default:
        return null;
    }
  }

  // ---------- sky ----------

  private updateSky(): void {
    const view = this.clock.current;
    if (!view) return;
    const minute = this.clock.minute(this.time.now);
    const rain = view.weather === 'pluie';
    this.night.setAlpha(Math.min(0.75, darkness(minute) + (rain ? 0.12 : 0)));
    const cam = this.cameras.main.worldView;
    this.rain.setPosition(cam.x - 20, cam.y - 10);
    this.rain.ops.x.loadConfig({ x: { min: 0, max: cam.width + 40 } });
    if (rain !== this.rain.emitting) {
      if (rain) this.rain.start();
      else this.rain.stop();
    }
    this.hud.setClock(view, minute);
  }

  /** The tile E acts on: corners in the colour of what would happen, and the hint above the hotbar. */
  private updateTarget(time: number): void {
    const g = this.target;
    g.clear();
    const me = this.players.get(this.me);
    const facing = this.facing();
    if (!me || !facing) {
      this.hud.setHint('', 'none');
      return;
    }
    const base = this.pending ?? me.view;
    const tx = base.x + DIR_STEP[facing][0];
    const ty = base.y + DIR_STEP[facing][1];
    if (this.building === DISMANTLE) this.hint = { verb: 'Démonter', tone: 'work' };
    else if (this.building) this.hint = { verb: `Poser : ${this.content.batiments[this.building]?.nom ?? this.building}`, tone: 'work' };
    else this.hint = describeTarget(this.tileInfo(tx, ty), this.selected, this.tools, this.content);
    this.hud.setHint(this.hint.verb, this.hint.tone, !!this.building);

    // A route's goal: a small marker where the click asked to go.
    if (this.route) {
      const [gx, gy] = this.route.goal;
      g.lineStyle(1, 0xf3d27a, 0.8).strokeCircle(gx * TILE + TILE / 2, gy * TILE + TILE / 2, 3 + Math.sin(time / 120));
    }
    // The hovered tile, faintly.
    if (this.hover && !(this.hover[0] === tx && this.hover[1] === ty)) {
      g.lineStyle(1, 0xffffff, 0.25).strokeRect(this.hover[0] * TILE + 0.5, this.hover[1] * TILE + 0.5, TILE - 1, TILE - 1);
    }
    if (this.building && this.building !== DISMANTLE) return; // the ghost shows the footprint instead
    const [color, alpha] = TONE_COLORS[this.hint.tone];
    const pulse = this.hint.verb ? 0.75 + 0.25 * Math.sin(time / 160) : 1;
    // Corner brackets, a pixel out when there is something to do.
    const out = this.hint.verb ? Math.round(1 + Math.sin(time / 160)) : 0;
    const x0 = tx * TILE - out + 0.5;
    const y0 = ty * TILE - out + 0.5;
    const x1 = (tx + 1) * TILE + out - 0.5;
    const y1 = (ty + 1) * TILE + out - 0.5;
    const c = 4;
    g.lineStyle(1, color, alpha * pulse);
    g.beginPath();
    g.moveTo(x0, y0 + c).lineTo(x0, y0).lineTo(x0 + c, y0);
    g.moveTo(x1 - c, y0).lineTo(x1, y0).lineTo(x1, y0 + c);
    g.moveTo(x1, y1 - c).lineTo(x1, y1).lineTo(x1 - c, y1);
    g.moveTo(x0 + c, y1).lineTo(x0, y1).lineTo(x0, y1 - c);
    g.strokePath();
    if (this.hint.tone === 'harvest' || this.hint.tone === 'foe') {
      g.fillStyle(color, 0.12 * pulse).fillRect(tx * TILE, ty * TILE, TILE, TILE);
    }
  }

  /** A soft round light, drawn over the night veil by the owl's lantern, and a pixel heart for tamed creatures. */
  private makeGlowTexture(): void {
    const heart = ['.XX.XX.', 'XXXXXXX', 'XXXXXXX', '.XXXXX.', '..XXX..', '...X...'];
    const hg = this.add.graphics();
    heart.forEach((row, y) =>
      [...row].forEach((ch, x) => {
        if (ch === 'X') hg.fillStyle(0xf37a90, 1).fillRect(x, y, 1, 1);
      }),
    );
    hg.generateTexture('heart', 7, 6);
    hg.destroy();
    const size = 96;
    const tex = this.textures.createCanvas('glow', size, size);
    if (!tex) return;
    const ctx = tex.getContext();
    const grad = ctx.createRadialGradient(size / 2, size / 2, 0, size / 2, size / 2, size / 2);
    grad.addColorStop(0, 'rgba(255, 214, 140, 0.55)');
    grad.addColorStop(0.5, 'rgba(255, 190, 110, 0.18)');
    grad.addColorStop(1, 'rgba(255, 180, 100, 0)');
    ctx.fillStyle = grad;
    ctx.fillRect(0, 0, size, size);
    tex.refresh();
    // The lanternes des brumes: a cold, small glow.
    const ms = 40;
    const mt = this.textures.createCanvas('glow-mist', ms, ms);
    if (!mt) return;
    const mc = mt.getContext();
    const mg = mc.createRadialGradient(ms / 2, ms / 2, 0, ms / 2, ms / 2, ms / 2);
    mg.addColorStop(0, 'rgba(150, 255, 235, 0.7)');
    mg.addColorStop(0.35, 'rgba(110, 220, 210, 0.25)');
    mg.addColorStop(1, 'rgba(90, 200, 200, 0)');
    mc.fillStyle = mg;
    mc.fillRect(0, 0, ms, ms);
    mt.refresh();
  }

  private updateGlows(): void {
    const dark = this.night.alpha;
    for (const c of this.creatures.values()) {
      // In the mist, creatures beyond sight are not seen at all.
      const seen = !this.hiddenByMist(c.view.x, c.view.y);
      c.sprite.setVisible(seen);
      c.bar.setVisible(seen);
      c.alert.setVisible(seen);
      c.tag.setVisible(seen && !!c.view.owner);
      if (c.glow) c.glow.setPosition(c.sprite.x, c.sprite.y).setAlpha(seen ? Math.min(1, dark * 1.6) : 0);
      if (c.tag.visible) c.tag.setPosition(c.sprite.x, c.sprite.y - (c.view.hp < c.view.maxHp ? 11 : 8));
      if (c.alert.text) c.alert.setPosition(c.sprite.x, c.sprite.y - 10);
    }
  }

  /** Show roughly 22 × 14 tiles, in whole zoom steps; fewer on a phone, where a tile must fit a finger. */
  private fitZoom(): void {
    const { width, height } = this.scale.gameSize;
    const zoom = Math.max(2, Math.floor(Math.min(width / (22 * TILE), height / (14 * TILE))));
    this.cameras.main.setZoom(zoom);
    this.hud?.setScale(zoom);
  }
}
