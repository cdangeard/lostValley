import { describe, expect, it } from 'vitest';
import raw from '../../assets/data/constellation.json';
import { hasIcon } from './icons';
import { canRefund, canTake, graph, levelProgress, matches, modLabel, nodeIcon, pathTo, REGIONS, sumMods, type Constellation } from './talents';

const g = graph(raw as unknown as Constellation);

describe('constellation', () => {
  it('starts from the heart', () => {
    expect(g.heart).toBe('coeur');
    expect(canTake(g, new Set(), 'terre-t1', 1)).toBe(true);
    expect(canTake(g, new Set(), 'terre-t2', 1)).toBe(false);
    expect(canTake(g, new Set(), 'terre-t1', 0)).toBe(false);
    expect(canTake(g, new Set(['terre-t1']), 'terre-t2', 1)).toBe(true);
  });

  it('gives back only what keeps the rest linked', () => {
    const taken = new Set(['terre-t1', 'terre-t2']);
    expect(canRefund(g, taken, 'terre-t1')).toBe(false);
    expect(canRefund(g, taken, 'terre-t2')).toBe(true);
    expect(canRefund(g, taken, 'sylve-t1')).toBe(false);
  });

  it('labels every modifier it uses', () => {
    for (const n of g.nodes.values()) {
      for (const [k, v] of Object.entries(n.mods)) expect(modLabel(k, v)).not.toBe(`${k} ${v}`);
    }
    expect(sumMods(g, ['lame-t1', 'lame-t3'])).toEqual({ vieMax: 4 });
  });

  it('gives every node a branch and an icon', () => {
    for (const n of g.nodes.values()) {
      if (n.type !== 'coeur') expect(REGIONS[n.region], n.id).toBeDefined();
      expect(hasIcon(nodeIcon(n)), n.id).toBe(true);
    }
  });

  it('finds the shortest way to a far node', () => {
    expect(pathTo(g, new Set(), 'terre-t3')).toEqual(['terre-t1', 'terre-t2', 'terre-t3']);
    expect(pathTo(g, new Set(['terre-t1', 'terre-t2']), 'terre-t3')).toEqual(['terre-t3']);
    expect(pathTo(g, new Set(['terre-t1']), 'terre-t1')).toEqual([]);
    // Each step can be taken in turn, whatever the target.
    for (const id of g.nodes.keys()) {
      const taken = new Set<string>();
      for (const step of pathTo(g, taken, id)) {
        expect(canTake(g, taken, step, 1), `${step} on the way to ${id}`).toBe(true);
        taken.add(step);
      }
      expect(id === g.heart || taken.has(id)).toBe(true);
    }
  });

  it('searches names, effects and types without accents', () => {
    const found = (q: string) => [...g.nodes.values()].filter((n) => matches(n, q)).map((n) => n.id);
    expect(found('ame liee')).toEqual(['sylve-k']);
    expect(found('pierre angulaire')).toHaveLength(10);
    expect(found('brume case')).toContain('brume-m3');
    expect(found('  ')).toEqual([]);
  });

  it('fills the experience bar', () => {
    expect(levelProgress(25, 20, 50)).toBeCloseTo(1 / 6);
    expect(levelProgress(10, 10, 0)).toBe(1);
  });
});
