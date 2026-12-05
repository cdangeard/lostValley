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
 * Frames of sprites/trees.png (48 × 64, trunk foot at TREE_FOOT): the big,
 * shaded trees drawn for the last two stages of oaks and firs. Grown trees
 * come in a few shapes, picked by the node's id.
 */
export const TREE_FRAMES: Record<string, { young: number; grown: number[] }> = {
  arbre: { young: 3, grown: [0, 1, 2] },
  sapin: { young: 6, grown: [4, 5] },
};
export const TREE_FOOT = { x: 24, y: 60, w: 48, h: 64 };

/** The trees.png frame for a node, or undefined when it is drawn small. */
export function treeFrame(n: NodeInfo & { id: number }): number | undefined {
  const t = TREE_FRAMES[n.kind];
  const f = NATURE_FRAMES[n.kind];
  if (!t || !f || n.depleted) return undefined;
  const last = f.stages.length - 1;
  const stage = Math.max(0, Math.min(n.stage, last));
  if (stage === last) return t.grown[Math.abs(n.id) % t.grown.length];
  if (stage === last - 1) return t.young;
  return undefined;
}

/** The size of the shadow a node casts on the ground, or null for none. */
export function shadowSize(n: NodeInfo & { id: number }): [w: number, h: number] | null {
  const big = treeFrame(n);
  if (big !== undefined) {
    const young = big === TREE_FRAMES[n.kind].young;
    if (n.kind === 'sapin') return young ? [22, 7] : [34, 11];
    return young ? [28, 9] : [44, 14];
  }
  if (n.depleted) return n.kind === 'arbre' || n.kind === 'sapin' ? [14, 5] : null;
  const f = NATURE_FRAMES[n.kind];
  const grown = !!f && n.stage >= f.stages.length - 1;
  switch (n.kind) {
    case 'rocher':
      return grown ? [18, 6] : n.stage === 1 ? [12, 4] : null;
    case 'buisson-baies':
      return n.stage >= 1 ? [18, 6] : null;
    default:
      return null;
  }
}
