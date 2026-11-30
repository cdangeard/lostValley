import type { Dir } from './net/protocol';

export const DIRS: Record<Dir, [number, number]> = { up: [0, -1], down: [0, 1], left: [-1, 0], right: [1, 0] };

/** The direction from one tile to a neighbouring one, if they touch. */
export function dirTo(fx: number, fy: number, tx: number, ty: number): Dir | null {
  for (const [d, [dx, dy]] of Object.entries(DIRS) as [Dir, [number, number]][]) {
    if (fx + dx === tx && fy + dy === ty) return d;
  }
  return null;
}

/**
 * The steps from (sx, sy) to the goal by breadth-first search over walkable
 * tiles. When the goal itself cannot be stood on (a tree, a villager…), the
 * path stops on a neighbouring tile and `face` says which way to turn to look
 * at it. Returns null when there is no way within `limit` tiles explored.
 */
export function findPath(
  sx: number,
  sy: number,
  gx: number,
  gy: number,
  walkable: (x: number, y: number) => boolean,
  limit = 2000,
): { steps: Dir[]; face: Dir | null } | null {
  if (sx === gx && sy === gy) return { steps: [], face: null };
  const goalOpen = walkable(gx, gy);
  const isGoal = (x: number, y: number) =>
    goalOpen ? x === gx && y === gy : Math.abs(x - gx) + Math.abs(y - gy) === 1;
  if (isGoal(sx, sy)) return { steps: [], face: goalOpen ? null : dirTo(sx, sy, gx, gy) };
  const key = (x: number, y: number) => `${x},${y}`;
  const from = new Map<string, { x: number; y: number; d: Dir } | null>([[key(sx, sy), null]]);
  const queue: [number, number][] = [[sx, sy]];
  // Prefer the axis with the longer way to go, so paths look natural.
  const order: Dir[] = Math.abs(gx - sx) >= Math.abs(gy - sy) ? ['left', 'right', 'up', 'down'] : ['up', 'down', 'left', 'right'];
  while (queue.length > 0 && from.size <= limit) {
    const [x, y] = queue.shift()!;
    for (const d of order) {
      const nx = x + DIRS[d][0];
      const ny = y + DIRS[d][1];
      const k = key(nx, ny);
      if (from.has(k) || !walkable(nx, ny)) continue;
      from.set(k, { x, y, d });
      if (isGoal(nx, ny)) {
        const steps: Dir[] = [];
        let cur: { x: number; y: number; d: Dir } | null | undefined = from.get(k);
        while (cur) {
          steps.unshift(cur.d);
          cur = from.get(key(cur.x, cur.y));
        }
        return { steps, face: goalOpen ? null : dirTo(nx, ny, gx, gy) };
      }
      queue.push([nx, ny]);
    }
  }
  return null;
}
