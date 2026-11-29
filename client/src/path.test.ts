import { describe, expect, it } from 'vitest';
import { findPath } from './path';

// '#' blocks, anything else is open.
function grid(rows: string[]) {
  return (x: number, y: number) => y >= 0 && y < rows.length && x >= 0 && x < rows[0].length && rows[y][x] !== '#';
}

describe('findPath', () => {
  it('walks straight when nothing is in the way', () => {
    expect(findPath(0, 0, 3, 0, grid(['....']))).toEqual({ steps: ['right', 'right', 'right'], face: null });
  });

  it('goes around a wall', () => {
    const p = findPath(0, 0, 2, 0, grid(['.#.', '...']));
    expect(p?.steps).toEqual(['down', 'right', 'right', 'up']);
  });

  it('stops next to a blocked goal and faces it', () => {
    expect(findPath(0, 0, 3, 0, grid(['...#']))).toEqual({ steps: ['right', 'right'], face: 'right' });
  });

  it('already next to a blocked goal: only turn', () => {
    expect(findPath(0, 0, 0, 1, grid(['.', '#']))).toEqual({ steps: [], face: 'down' });
  });

  it('gives up when there is no way', () => {
    expect(findPath(0, 0, 2, 0, grid(['.#.']))).toBeNull();
  });
});
