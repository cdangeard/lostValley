import { describe, expect, it } from 'vitest';
import raw from '../../assets/data/contenu.json';
import type { Content } from './content';
import { NATURE_FRAMES, TREE_FRAMES, natureFrame, nodeBlocks, nodeMature, shadowSize, sways, thingFrame, treeFrame } from './nature';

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

describe('big trees', () => {
  it('draws the last two stages of oaks and firs big, the rest small', () => {
    expect(treeFrame({ id: 4, kind: 'arbre', stage: 3, depleted: false })).toBe(TREE_FRAMES.arbre.grown[0]);
    expect(treeFrame({ id: 4, kind: 'arbre', stage: 2, depleted: false })).toBe(TREE_FRAMES.arbre.young);
    expect(treeFrame({ id: 4, kind: 'arbre', stage: 1, depleted: false })).toBeUndefined();
    expect(treeFrame({ id: 4, kind: 'arbre', stage: 3, depleted: true })).toBeUndefined();
    expect(treeFrame({ id: 7, kind: 'sapin', stage: 3, depleted: false })).toBe(TREE_FRAMES.sapin.grown[1]);
    expect(treeFrame({ id: 7, kind: 'rocher', stage: 2, depleted: false })).toBeUndefined();
  });

  it('gives grown trees a wide shadow and seedlings none', () => {
    expect(shadowSize({ id: 1, kind: 'arbre', stage: 3, depleted: false })).toEqual([36, 12]);
    expect(shadowSize({ id: 1, kind: 'arbre', stage: 0, depleted: false })).toBeNull();
    expect(shadowSize({ id: 1, kind: 'arbre', stage: 3, depleted: true })).toEqual([18, 7]);
    expect(shadowSize({ id: 1, kind: 'fleur-des-pres', stage: 1, depleted: false })).toBeNull();
  });
});

describe('variety', () => {
  it('varies grown rocks by id and keeps seedlings the same', () => {
    const rock = (id: number) => thingFrame({ id, kind: 'rocher', stage: 2, depleted: false });
    expect(new Set([0, 1, 2].map(rock)).size).toBe(3);
    expect(thingFrame({ id: 5, kind: 'arbre', stage: 0, depleted: false })).toBe(58);
    expect(thingFrame({ id: 5, kind: 'licorne', stage: 0, depleted: false })).toBeUndefined();
  });

  it('bends plants in the wind, not rocks or stumps', () => {
    expect(sways({ kind: 'herbes', stage: 1, depleted: false })).toBe(true);
    expect(sways({ kind: 'rocher', stage: 2, depleted: false })).toBe(false);
    expect(sways({ kind: 'arbre', stage: 3, depleted: true })).toBe(false);
  });
});
