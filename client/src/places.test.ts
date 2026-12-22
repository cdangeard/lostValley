import { describe, expect, it } from 'vitest';
import { Places } from './places';

const glade = { name: 'Clairière', x: 4, y: 4, w: 2, h: 2 };
const wood = { name: 'Bois', x: 2, y: 2, w: 8, h: 8 };

describe('places', () => {
  it('announces a place once on the way in', () => {
    const p = new Places([glade, wood]);
    expect(p.enter(0, 0, 0)).toBeNull();
    expect(p.enter(2, 2, 100)).toBe('Bois');
    expect(p.enter(3, 2, 200)).toBeNull();
    expect(p.enter(4, 4, 300)).toBe('Clairière'); // the smaller one wins
    expect(p.enter(10, 10, 400)).toBeNull();
  });

  it('stays quiet when the player steps in and out', () => {
    const p = new Places([wood]);
    expect(p.enter(2, 2, 0)).toBe('Bois');
    p.enter(1, 2, 30_000);
    expect(p.enter(2, 2, 80_000)).toBeNull();
    p.enter(1, 2, 90_000);
    expect(p.enter(2, 2, 200_000)).toBe('Bois');
  });
});
