import type { Dir } from './net/protocol';

/**
 * The sprite sheets drawn by server/cmd/genassets: how they are cut, and
 * which frame shows what. Sprites are placed by the centre of their tile;
 * the origins below put their feet near the bottom of it.
 */

export type Season = 'Printemps' | 'Été' | 'Automne' | 'Hiver';
export const SEASONS: Season[] = ['Printemps', 'Été', 'Automne', 'Hiver'];
export const seasonRow = (season: string): number => Math.max(0, SEASONS.indexOf(season as Season));

/** people.png: 24 × 32, feet at y 30; 3 rows per person, one column per pose. */
export const PEOPLE = { w: 24, h: 32, cols: 9, originY: 24 / 32 };
const PERSON_ROW: Record<string, number> = { joueur: 0, bram: 1, ysolde: 2, pimprenelle: 3 };

/** beasts.png: 32 × 32 facing right, feet at y 28; one row per species. */
export const BEASTS = { w: 32, h: 32, cols: 7, originY: 21 / 32 };
const BEAST_ROW: Record<string, number> = {
  'rongeur-racine': 0,
  'corbeau-voleur': 1,
  ronceau: 2,
  'scarabee-galet': 3,
  'chevre-lichen': 4,
  'loup-ronce': 5,
  'hibou-lanterne': 6,
};
/** Creatures that fly: their shadow stays on the ground, small. */
export const FLIERS = new Set(['corbeau-voleur', 'hibou-lanterne']);

/** things.png: 32 × 40, foot at y 36; three pages: at rest, leaning left, leaning right. */
export const THINGS = { w: 32, h: 40, page: 96, originY: 29 / 40 };

/** buildings.png: 48 × 64, the footprint's bottom left corner at (8, 60). */
export const HOUSES = { w: 48, h: 64, originX: 8 / 48, originY: 60 / 64 };
/** The wide buildings: what lies on the ground or at the back, and what stands in front. */
export const HOUSE_FRAMES: Record<string, { main: number; front?: number }> = {
  atelier: { main: 0 },
  sechoir: { main: 1 },
  enclos: { main: 2, front: 3 },
};

/** trees.png: 64 × 80, foot at (32, 75); a row per season, three wind phases of ten kinds. */
export const TREES = { w: 64, h: 80, kinds: 10, phases: 3, originX: 0.5, originY: 75 / 80 };

/** tools.png: 24 × 24, held at (4, 20). */
export const TOOLS = { size: 24, originX: 4 / 24, originY: 20 / 24 };
export const TOOL_FRAMES: Record<string, number> = { hache: 0, pioche: 1, faux: 2, houe: 3, arrosoir: 4 };

export type Motion = 'idle' | 'walk' | 'work';

const WORK_MS = 260; // a whole swing
const WALK_MS = 90; // one of the four walking frames

/** The column of a pose, `at` ms into the motion. */
export function poseColumn(motion: Motion, at: number): number {
  switch (motion) {
    case 'walk':
      return 2 + (Math.floor(at / WALK_MS) % 4);
    case 'work':
      return 6 + Math.min(2, Math.floor(at / (WORK_MS / 3)));
    default:
      return Math.floor(at / 620) % 2;
  }
}
export const isWorking = (at: number): boolean => at >= 0 && at < WORK_MS;

/** The people.png frame, and whether to mirror it (they are drawn facing right). */
export function personFrame(who: string, dir: Dir, motion: Motion, at: number): { frame: number; flip: boolean } {
  const row = (PERSON_ROW[who] ?? 0) * 3 + (dir === 'down' ? 0 : dir === 'up' ? 1 : 2);
  return { frame: row * PEOPLE.cols + poseColumn(motion, at), flip: dir === 'left' };
}

/** The beasts.png frame; `low` is burrowed, or lying down. */
export function beastFrame(kind: string, motion: Motion, low: boolean, at: number): number {
  const row = (BEAST_ROW[kind] ?? 0) * BEASTS.cols;
  if (low) return row + 6;
  if (motion === 'walk') return row + 2 + (Math.floor(at / (FLIERS.has(kind) ? 75 : 95)) % 4);
  return row + (Math.floor(at / 560) % 2);
}

/** The trees.png frame of a kind of tree (see nature.ts) in a season, leaning with the wind. */
export function treeSheetFrame(kind: number, season: number, phase: number): number {
  return season * TREES.kinds * TREES.phases + phase * TREES.kinds + kind;
}

/**
 * How the wind bends what stands at (x, y): 0 upright, 1 left, 2 right.
 * Gusts cross the valley from west to east, so neighbours sway together.
 */
export function windPhase(x: number, y: number, time: number): number {
  const gust = Math.sin(time / 900 - x / 70 - y / 160) + 0.55 * Math.sin(time / 370 - x / 31 + y / 47);
  return gust > 0.75 ? 2 : gust < -0.95 ? 1 : 0;
}
