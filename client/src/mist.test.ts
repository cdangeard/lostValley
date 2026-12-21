import { describe, expect, it } from 'vitest';
import { MistField, mistSight } from './mistField';
import type { Content } from './content';

function field(rows: string[]): MistField {
  const w = rows[0].length;
  const mist = new Uint8Array(w * rows.length);
  rows.forEach((row, y) => [...row].forEach((c, x) => (mist[y * w + x] = c === '%' ? 1 : 0)));
  return new MistField(w, rows.length, mist);
}

describe('mist', () => {
  it('explores mist tiles within sight, like the server', () => {
    const f = field(['..%%%%%%%%', '..%%%%%%%%']);
    expect(f.explore(0, 0, 4)).toBe(true);
    expect(f.isExplored(4, 0)).toBe(true);
    expect(f.isExplored(5, 0)).toBe(false);
    expect(f.isExplored(1, 0)).toBe(false); // not mist
    expect(f.explore(0, 0, 4)).toBe(false); // nothing new
  });

  it('reads the base64 record sent by the server', () => {
    const f = field(['%%%%%%%%', '%%%%%%%%']);
    // Tiles 0 and 9: bytes 0b00000001, 0b00000010.
    f.load(btoa(String.fromCharCode(1, 2)));
    expect(f.isExplored(0, 0)).toBe(true);
    expect(f.isExplored(1, 1)).toBe(true);
    expect(f.isExplored(1, 0)).toBe(false);
    f.load('not base64 at all!');
    expect(f.isExplored(0, 0)).toBe(false);
  });

  it('hides what lies beyond sight, only in the mist', () => {
    const f = field(['....%%%%%%%%']);
    expect(f.visible(2, 0, 0, 0, 1)).toBe(true); // out of the mist
    expect(f.visible(5, 0, 0, 0, 4)).toBe(false);
    expect(f.visible(5, 0, 2, 0, 4)).toBe(true);
  });

  it('sees farther after an infusion of the mists', () => {
    const content = { brume: { vue: 4, vueMonstres: 3 }, cuisine: { 'infusion-des-brumes': { ingredients: {}, bonus: { vueBrume: 2 } } } } as unknown as Content;
    expect(mistSight(content, '')).toBe(4);
    expect(mistSight(content, 'infusion-des-brumes')).toBe(6);
    expect(mistSight(content, '', { vueBrume: 3 })).toBe(7);
    expect(mistSight(content, 'infusion-des-brumes', { vueBrume: 1, grandFestin: 1 })).toBe(9);
  });
});
