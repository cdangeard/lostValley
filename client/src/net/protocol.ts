// Mirror of server/internal/protocol/messages.go. Change both together.

export const PROTOCOL_VERSION = 10;

export type Dir = 'up' | 'down' | 'left' | 'right';

// ---------- client → server ----------

export interface Hello { t: 'hello'; version: number; playerId: string; name?: string }
/** Step one tile; with face, only turn to dir in place (free, even au pas). */
export interface Move { t: 'move'; seq: number; dir: Dir; face?: boolean }
/** item: a tool ("houe"…), a seed ("graine-navet"…) or "" for bare hands. */
export interface Use { t: 'use'; seq: number; item: string }
/** Spend one combat tick doing nothing (only au pas). */
export interface Wait { t: 'wait'; seq: number }
/** Place a building with its top-left tile at x, y; it must cover the faced tile. */
export interface Build { t: 'build'; seq: number; kind: string; x: number; y: number }
/** Take down the faced building; its cost comes back. */
export interface Dismantle { t: 'dismantle'; seq: number }
/** Move items between the bag and the house chest; count <= 0 moves the whole stack. */
export interface ChestMove { t: 'chest_move'; seq: number; op: 'deposer' | 'prendre'; item: string; count: number }
/** Take a node of the constellation (linked to one taken, costs a point), or give it back (costs seeds of oblivion). */
export interface Talent { t: 'talent'; seq: number; node: string; op: 'prendre' | 'retirer' }
/** Make a romance token (bouquet, pendant) from its recipe; the workshop must stand. */
export interface Craft { t: 'craft'; seq: number; item: string }
/** Cook a dish at the faced pot, from the ingredients in the bag. */
export interface Cook { t: 'cook'; seq: number; dish: string }
/** Summon the creature of a card (again: send it back), or set it free. Slot from 0. */
export interface CardMsg { t: 'card'; seq: number; slot: number; op: 'invoquer' | 'relacher' }
export type ClientMessage = Hello | Move | Use | Wait | Build | Dismantle | ChestMove | Talent | Craft | Cook | CardMsg;

// ---------- server → client ----------

export interface PlayerView { id: string; name: string; x: number; y: number; facing: Dir; sleeping?: boolean; hp: number }

export interface ResourceView {
  id: number;
  kind: string; // a species of contenu.json "nature"
  x: number;
  y: number;
  hits: number;
  stage: number; // 0 = seedling … grown
  depleted: boolean;
  removed?: boolean; // uprooted for good
}

/** labour: tilled soil · culture: growing or ripe · fane: withered · friche: weeds · '': gone */
export type PlotState = 'labour' | 'culture' | 'fane' | 'friche' | '';

export interface PlotView {
  x: number;
  y: number;
  state: PlotState;
  crop?: string;
  growth?: number;
  days?: number;
  watered?: boolean;
}

export interface ClockView {
  day: number;
  minute: number; // minutes since midnight
  year: number;
  season: string;
  seasonDay: number;
  weather: 'soleil' | 'pluie';
  minuteMs: number; // real ms per game minute
}

export interface StatsView {
  hp: number;
  maxHp: number;
  energy: number;
  maxEnergy: number;
  water: number;
  waterMax: number;
  meal?: string; // the dish eaten today: its bonus lasts until morning
}

export interface Tile { x: number; y: number }

export interface CreatureView {
  id: number;
  kind: string;
  x: number;
  y: number;
  facing: Dir;
  hp: number;
  maxHp: number;
  armor?: number;
  burrowed?: boolean;
  stunned?: boolean;
  wave?: boolean;
  warn?: Tile[]; // tiles its next blow will hit
  peaceful?: boolean; // never attacks
  submissive?: boolean; // gave in: can be fed
  tamer?: string; // wild: the player taming it, whom it follows
  tamerName?: string;
  step?: number; // wild: taming steps done (contenu.json etapes); all done = ready to capture
  walked?: number; // wild: tiles walked for the current marcher step
  walkNeed?: number; // wild: tiles that step asks of its tamer
  owner?: string; // captured: the player whose card it is
  ownerName?: string;
  card?: number; // captured: its card slot, from 1
  mode?: 'suit' | 'maison'; // summoned at its player's side · installed in its habitat
  resting?: boolean; // worn out: until morning
  home?: number; // installed: the ID of its habitat
  fed?: boolean;
  job?: string; // summoned: the action of its player it keeps repeating around them
  sated?: boolean; // ate less than an hour ago: refuses food until satedUntil
  satedUntil?: number; // minute of the day
  alert?: 'vu' | 'cherche'; // hostile: spotted a player and goes for them / lost them and looks around
}

/** One of the player's creature cards; no kind = an empty slot. */
export interface CardView {
  kind?: string;
  hp?: number;
  maxHp?: number;
  out?: '' | 'suit' | 'maison'; // in the card · summoned · installed in its habitat
  resting?: boolean; // worn out: cannot be summoned before morning
  fed?: boolean;
}

export interface ProgressView {
  level: number;
  xp: number; // total
  levelXp: number; // total at the start of this level
  nextXp: number; // total for the next level; 0 at the top
  points: number; // talent points to spend
  talents: string[]; // nodes taken, besides the heart
}

export interface BuildingView {
  id: number;
  kind: string;
  x: number; // top-left tile
  y: number;
  w: number;
  h: number;
  hp?: number;
  load?: number;
  ready?: number;
}

/** engaged: "au pas" (step-by-step combat) · ready: the world waits for you */
export interface TurnView { engaged: boolean; ready: boolean; tick: number }

export interface Welcome {
  t: 'welcome';
  version: number;
  you: string;
  map: string;
  players: PlayerView[];
  resources: ResourceView[];
  plots: PlotView[];
  clock: ClockView;
  tools: string[];
  inventory: Record<string, number> | null;
  stats: StatsView;
  creatures: CreatureView[];
  buildings: BuildingView[];
  claim: string; // one char per tile, row by row: '1' inside the domain
  turn: TurnView;
  progress: ProgressView;
  villagers: VillagerView[] | null;
  bonds: BondView[] | null;
  cards: CardView[] | null;
  /** Where the player has seen through the mist: one bit per tile, row by row, base64 (see mist.ts). */
  explored?: string;
}

export interface VillagerView { id: string; x: number; y: number; facing: Dir; spouse?: string }

/** '' · couple: accepted the bouquet · fiance: accepted the pendant · marie: lives in the house */
export type Stage = '' | 'couple' | 'fiance' | 'marie';

export interface BondView {
  villager: string;
  points: number;
  hearts: number;
  maxHearts: number; // 8 until a couple, then 10
  stage?: Stage;
  talked?: boolean; // talked to today
  gifted?: boolean; // gave a gift today
  wedding?: number; // engaged: day of the wedding
}

export type Mood = 'parle' | 'scene' | 'adore' | 'aime' | 'neutre' | 'deteste' | 'deja' | 'refus' | 'bouquet' | 'pendentif';
export interface DialogueMsg { t: 'dialogue'; villager: string; mood: Mood; lines: string[]; delta?: number }
export interface VillagerMsg { t: 'villager'; villager: VillagerView }
export interface BondsMsg { t: 'bonds'; bonds: BondView[] }
export interface PlayerMsg { t: 'player'; player: PlayerView }
export interface PlayerLeft { t: 'player_left'; id: string }
export interface ResourceMsg { t: 'resource'; resource: ResourceView }
export interface InventoryMsg { t: 'inventory'; items: Record<string, number> }
export interface PlotMsg { t: 'plot'; plot: PlotView }
export interface PlotsMsg { t: 'plots'; plots: PlotView[] }
export interface ClockMsg { t: 'clock'; clock: ClockView }
export interface StatsMsg { t: 'stats'; stats: StatsView }
export type NoticeCode =
  | 'morning'
  | 'fainted'
  | 'waiting'
  | 'ko'
  | 'wave'
  | 'wave_over'
  | 'uprooted'
  | 'workshop'
  | 'dried'
  | 'drying'
  | 'level_up'
  | 'fed'
  | 'not_hungry'
  | 'tamed'
  | 'needs_habitat'
  | 'submissive'
  | 'taming_step' // arg: the species; one more step done
  | 'taming_wait' // arg: the species; not what it wants now
  | 'taming_taken' // arg: who is taming it
  | 'captured' // arg: the species
  | 'cards_full'
  | 'summoned'
  | 'recalled'
  | 'released'
  | 'installed'
  | 'pet_tired'
  | 'produce'
  | 'scared'
  | 'villager_arrived'
  | 'couple'
  | 'engaged'
  | 'wedding'
  | 'spouse_help'
  | 'crafted'
  | 'cooking' // facing the pot: open the recipe book
  | 'cooked' // arg: the dish
  | 'ate' // arg: the dish
  | 'lore'; // arg: what is carved on the stele
export interface NoticeMsg { t: 'notice'; code: NoticeCode; arg?: string }
export interface ProgressMsg { t: 'progress'; progress: ProgressView }
export interface CreatureMsg { t: 'creature'; creature: CreatureView }
export interface CreatureGone { t: 'creature_gone'; id: number; how: 'mort' | 'fuite' | 'capture' | 'rappel' }
export interface CardsMsg { t: 'cards'; cards: CardView[] }
/** A summoned creature copied its player's action on x, y. */
export interface MimicMsg { t: 'mimic'; id: number; x: number; y: number; action: string }
export interface BuildingMsg { t: 'building'; building: BuildingView }
export interface BuildingGone { t: 'building_gone'; id: number }
export interface ClaimMsg { t: 'claim'; claim: string }
export interface ChestMsg { t: 'chest'; items: Record<string, number>; open?: boolean }
export interface TurnMsg { t: 'turn'; turn: TurnView }
export interface HitMsg {
  t: 'hit';
  target: 'player' | 'creature' | 'building';
  id: string;
  x: number;
  y: number;
  amount: number;
  dodged?: boolean;
}
export interface Ack { t: 'ack'; seq: number; ok: boolean; reason?: string }
export interface ErrorMsg { t: 'error'; message: string }

export type ServerMessage =
  | Welcome
  | PlayerMsg
  | PlayerLeft
  | ResourceMsg
  | InventoryMsg
  | PlotMsg
  | PlotsMsg
  | ClockMsg
  | StatsMsg
  | NoticeMsg
  | CreatureMsg
  | CreatureGone
  | BuildingMsg
  | BuildingGone
  | ClaimMsg
  | ChestMsg
  | TurnMsg
  | HitMsg
  | ProgressMsg
  | DialogueMsg
  | VillagerMsg
  | BondsMsg
  | CardsMsg
  | MimicMsg
  | Ack
  | ErrorMsg;
