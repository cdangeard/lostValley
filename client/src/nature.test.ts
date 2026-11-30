import { describe, expect, it } from 'vitest';
import raw from '../../assets/data/contenu.json';
import type { Content } from './content';
import { NATURE_FRAMES, natureFrame, nodeBlocks, nodeMature } from './nature';

const content = raw as Content;

describe('nature', () => {
  it('has a frame for every stage of every species', () => {
    for (const [kind, def] of Object.entries(content.nature ?? {})) {
      const f = NATURE_FRAMES[kind];
      expect(f, kind).toBeDefined();
      expect(f.stages.length, kind).toBe(def.stades.length + 1);
      if (!def.disparait) expect(f.depleted, kind).toBeDefined();
    }
  });

  it('draws young, grown and depleted nodes', () => {
    expect(natureFrame({ kind: 'arbre', stage: 0, depleted: false })).toBe(58);
    expect(natureFrame({ kind: 'arbre', stage: 3, depleted: false })).toBe(0);
    expect(natureFrame({ kind: 'arbre', stage: 3, depleted: true })).toBe(1);
    expect(natureFrame({ kind: 'licorne', stage: 0, depleted: false })).toBeUndefined();
  });

  it('knows what blocks the way', () => {
    expect(nodeBlocks({ kind: 'arbre', stage: 0, depleted: false }, content)).toBe(false);
    expect(nodeBlocks({ kind: 'arbre', stage: 2, depleted: false }, content)).toBe(true);
    expect(nodeBlocks({ kind: 'arbre', stage: 3, depleted: true }, content)).toBe(true);
    expect(nodeBlocks({ kind: 'rocher', stage: 2, depleted: true }, content)).toBe(false);
    expect(nodeBlocks({ kind: 'champignon', stage: 1, depleted: false }, content)).toBe(false);
    expect(nodeMature({ kind: 'champignon', stage: 1, depleted: false }, content)).toBe(true);
  });
});
