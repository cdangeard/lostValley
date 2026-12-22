import type { Content, NatureDef } from './content';

/**
 * Frames of sprites/entities.png for wild plants and rocks (see
 * server/cmd/genassets): one per stage, young to grown, then the depleted
 * look (stump, rubble, cut grass, bare bush). Picked plants that vanish have
 * no depleted frame.
 */
export const NATURE_FRAMES: Record<string, { stages: number[]; depleted?: number }> = {
  arbre: { stages: [58, 59, 60, 0], depleted: 1 },
  sapin: { stages: [63, 64, 65, 61], depleted: 62 },
  rocher: { stages: [66, 67, 2], depleted: 3 },
  herbes: { stages: [68, 4], depleted: 5 },
  roseau: { stages: [71, 72, 69], depleted: 70 },
  'buisson-baies': { stages: [73, 74, 75], depleted: 74 },
  champignon: { stages: [76, 77] },
  'fleur-des-pres': { stages: [78, 79] },
  'lanterne-des-brumes': { stages: [81, 82] },
};
export const F_STELE = 80;

/** What the client knows of a resource node. */
export interface NodeInfo {
  kind: string;
  stage: number;
  depleted: boolean;
}

/** The frame to draw a node with, or undefined for an unknown kind. */
export function natureFrame(n: NodeInfo): number | undefined {
  const f = NATURE_FRAMES[n.kind];
  if (!f) return undefined;
  if (n.depleted) return f.depleted ?? f.stages[f.stages.length - 1];
  return f.stages[Math.max(0, Math.min(n.stage, f.stages.length - 1))];
}

/** The stage of a grown node of this species. */
export function matureStage(def: NatureDef | undefined): number {
  return def?.stades.length ?? 0;
}

/** Whether a node stops movement (world.ResourceNode.blocks). */
export function nodeBlocks(n: NodeInfo, content: Content): boolean {
  const def = content.nature?.[n.kind];
  if (!def) return !n.depleted;
  if (n.depleted) return !!def.souche;
  return n.stage >= def.bloqueDes;
}

/** Whether a node is fully grown and standing. */
export function nodeMature(n: NodeInfo, content: Content): boolean {
  return !n.depleted && n.stage >= matureStage(content.nature?.[n.kind]);
}

/**
 * Kinds of sprites/trees.png (see art.ts): the big trees drawn for the last
 * two stages of oaks and firs. Grown trees come in a few shapes, picked by
 * the node's id.
 */
export const TREE_FRAMES: Record<string, { young: number; grown: number[] }> = {
  arbre: { young: 5, grown: [0, 1, 3, 4] },
  sapin: { young: 9, grown: [6, 7, 8] },
};

const BLOSSOM = 2;

/** Other pictures of the same thing in things.png, so no two rocks need look alike. */
const VARIANTS: Record<number, number[]> = {
  2: [2, 83, 84], // rock
  3: [3, 85], // rubble
  4: [4, 86, 87], // tall grass
  1: [1, 88], // stump
  79: [79, 89, 90], // meadow flowers
  77: [77, 91], // mushrooms
  69: [69, 92], // reeds
  75: [75, 93], // berry bush
};

/** The things.png frame for a node drawn small, or undefined for an unknown kind. */
export function thingFrame(n: NodeInfo & { id: number }): number | undefined {
  const f = natureFrame(n);
  if (f === undefined) return undefined;
  const v = VARIANTS[f];
  return v ? v[Math.abs(n.id) % v.length] : f;
}

const STIFF = new Set(['rocher']);
/** Whether the wind moves a node. */
export function sways(n: NodeInfo): boolean {
  return !STIFF.has(n.kind) && !n.depleted;
}

/** The kind of tree (a column of trees.png) for a node, or undefined when it is drawn small. */
export function treeFrame(n: NodeInfo & { id: number }): number | undefined {
  const t = TREE_FRAMES[n.kind];
  const f = NATURE_FRAMES[n.kind];
  if (!t || !f || n.depleted) return undefined;
  const last = f.stages.length - 1;
  const stage = Math.max(0, Math.min(n.stage, last));
  if (stage === last) {
    // One oak in thirteen is of the kind that blossoms pink in spring.
    if (n.kind === 'arbre' && Math.abs(n.id) % 13 === 0) return BLOSSOM;
    return t.grown[Math.abs(n.id) % t.grown.length];
  }
  if (stage === last - 1) return t.young;
  return undefined;
}

/** The size of the shadow a node casts on the ground, or null for none. */
export function shadowSize(n: NodeInfo & { id: number }): [w: number, h: number] | null {
  const big = treeFrame(n);
  if (big !== undefined) {
    const young = big === TREE_FRAMES[n.kind].young;
    if (n.kind === 'sapin') return young ? [20, 7] : [30, 10];
    return young ? [22, 7] : [36, 12];
  }
  if (n.depleted) return n.kind === 'arbre' || n.kind === 'sapin' ? [18, 7] : null;
  const f = NATURE_FRAMES[n.kind];
  const grown = !!f && n.stage >= f.stages.length - 1;
  switch (n.kind) {
    case 'rocher':
      return grown ? [22, 8] : n.stage === 1 ? [12, 4] : null;
    case 'buisson-baies':
      return n.stage >= 1 ? [22, 8] : null;
    default:
      return null;
  }
}
