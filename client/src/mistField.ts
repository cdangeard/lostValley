import type { Content } from './content';

/**
 * Where the mist of the Bois des Brumes lies, and where the player has seen
 * through it (see mist.ts). No Phaser here, so it can be tested.
 */

const UNSEEN = 0.86; // fog thickness where nobody has looked yet
const SEEN = 0.45; // where the player has already been

/** How far the player sees in the mist, with the dish of the day and their talents (summed modifiers). */
export function mistSight(content: Content, meal: string, talents: Record<string, number> = {}): number {
  const base = content.brume?.vue ?? 4;
  const bonus = (meal && content.cuisine?.[meal]?.bonus?.vueBrume) || 0;
  return Math.max(1, base + bonus * (talents.grandFestin ? 2 : 1) + (talents.vueBrume ?? 0));
}

/** Where the mist lies, and where the player has seen through it. */
export class MistField {
  readonly explored: Uint8Array;

  constructor(
    readonly w: number,
    readonly h: number,
    readonly mist: Uint8Array,
  ) {
    this.explored = new Uint8Array(w * h);
  }

  isMist(x: number, y: number): boolean {
    return x >= 0 && y >= 0 && x < this.w && y < this.h && this.mist[y * this.w + x] === 1;
  }

  isExplored(x: number, y: number): boolean {
    return this.isMist(x, y) && this.explored[y * this.w + x] === 1;
  }

  /** Reads the server's record (protocol.Welcome.explored): one bit per tile, base64. */
  load(b64: string | undefined): void {
    this.explored.fill(0);
    if (!b64) return;
    let bytes: string;
    try {
      bytes = atob(b64);
    } catch {
      return;
    }
    if (bytes.length !== Math.ceil((this.w * this.h) / 8)) return;
    for (let i = 0; i < this.w * this.h; i++) {
      if (this.mist[i] && bytes.charCodeAt(i >> 3) & (1 << (i & 7))) this.explored[i] = 1;
    }
  }

  /** Marks the mist tiles seen from (x, y), as the server does; true if any is new. */
  explore(x: number, y: number, r: number): boolean {
    let changed = false;
    for (let dy = -r; dy <= r; dy++) {
      for (let dx = -r; dx <= r; dx++) {
        if (dx * dx + dy * dy > r * r) continue;
        const tx = x + dx;
        const ty = y + dy;
        if (!this.isMist(tx, ty)) continue;
        const i = ty * this.w + tx;
        if (!this.explored[i]) {
          this.explored[i] = 1;
          changed = true;
        }
      }
    }
    return changed;
  }

  /** Whether something on tile (x, y) can be seen by a player on (px, py). */
  visible(x: number, y: number, px: number, py: number, r: number): boolean {
    if (!this.isMist(x, y)) return true;
    const dx = x - px;
    const dy = y - py;
    return dx * dx + dy * dy <= r * r;
  }

  /** The fog's thickness on a tile before the player's own clearing: 0 to 1. */
  thickness(x: number, y: number): number {
    if (!this.isMist(x, y)) return 0;
    return this.explored[y * this.w + x] ? SEEN : UNSEEN;
  }
}
