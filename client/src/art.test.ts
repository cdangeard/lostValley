import { describe, expect, it } from 'vitest';
import { BEASTS, PEOPLE, beastFrame, personFrame, poseColumn, seasonRow, treeSheetFrame, windPhase } from './art';

describe('sprite sheets', () => {
  it('mirrors people walking left and keeps one block of rows per person', () => {
    const right = personFrame('joueur', 'right', 'idle', 0);
    const left = personFrame('joueur', 'left', 'idle', 0);
    expect(left.frame).toBe(right.frame);
    expect([left.flip, right.flip]).toEqual([true, false]);
    expect(personFrame('bram', 'down', 'idle', 0).frame).toBe(3 * PEOPLE.cols);
  });

  it('walks in four frames and swings in three', () => {
    const walk = new Set(Array.from({ length: 40 }, (_, i) => poseColumn('walk', i * 30)));
    expect([...walk].sort()).toEqual([2, 3, 4, 5]);
    expect([0, 100, 200, 900].map((t) => poseColumn('work', t))).toEqual([6, 7, 8, 8]);
  });

  it('has a lying frame per creature', () => {
    expect(beastFrame('rongeur-racine', 'walk', true, 500)).toBe(6);
    expect(beastFrame('loup-ronce', 'idle', true, 0)).toBe(5 * BEASTS.cols + 6);
  });

  it('gives each season its own trees, and the first to an unknown one', () => {
    expect(treeSheetFrame(4, seasonRow('Hiver'), 2)).toBe(3 * 30 + 24);
    expect(seasonRow('?')).toBe(0);
  });

  it('sways neighbours together', () => {
    let same = 0;
    for (let t = 0; t < 200; t++) if (windPhase(100, 100, t * 100) === windPhase(104, 100, t * 100)) same++;
    expect(same).toBeGreaterThan(160);
  });
});
