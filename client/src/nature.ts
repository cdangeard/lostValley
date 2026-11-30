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
