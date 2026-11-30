import type { Dir } from './net/protocol';

/** A tap shorter than this only turns the player; holding longer walks. */
export const TURN_HOLD_MS = 140;
/** A key pressed while the previous action plays is kept this long, then dropped. */
export const BUFFER_MS = 260;
/** Right after a step, a new direction walks at once instead of turning first. */
export const WALK_GRACE_MS = 260;

export type DirIntent = { kind: 'face' | 'move'; dir: Dir };

/**
 * Turns arrow presses into "face" and "move" intents:
 * - a tap on a direction the player does not face only turns them in place;
 * - holding it, or pressing the direction already faced, walks;
 * - while walking, a new direction walks straight away (no pause to turn);
 * - a tap that comes while the last action is still playing is remembered
 *   for a moment, so quick inputs are never lost.
 */
export class DirInput {
  private held: Dir[] = []; // in the order pressed: the last one wins
  private walkFrom = new Map<Dir, number>(); // when holding a direction starts to walk
  private queued: { intent: DirIntent; at: number } | null = null;
  private lastStep = -Infinity;

  press(dir: Dir, now: number, facing: Dir | undefined): void {
    this.held = this.held.filter((d) => d !== dir);
    this.held.push(dir);
    const walking = now - this.lastStep < WALK_GRACE_MS;
    const step = facing === dir || walking;
    this.walkFrom.set(dir, step ? now : now + TURN_HOLD_MS);
    this.queued = { intent: { kind: step ? 'move' : 'face', dir }, at: now };
  }

  release(dir: Dir): void {
    this.held = this.held.filter((d) => d !== dir);
    this.walkFrom.delete(dir);
  }

  /** Forget everything, e.g. when a panel takes the keyboard. */
  clear(): void {
    this.held = [];
    this.walkFrom.clear();
    this.queued = null;
  }

  get holding(): Dir | undefined {
    return this.held[this.held.length - 1];
  }

  /** What the arrows ask for right now, given where the player faces. */
  want(now: number, facing: Dir | undefined): DirIntent | null {
    if (this.queued && now - this.queued.at > BUFFER_MS) this.queued = null;
    if (this.queued) {
      // A queued turn the player already made (e.g. by walking) is moot.
      if (this.queued.intent.kind === 'face' && this.queued.intent.dir === facing) this.queued = null;
      else return this.queued.intent;
    }
    const dir = this.holding;
    if (!dir) return null;
    if (now < (this.walkFrom.get(dir) ?? now)) return null; // a tap that turned: wait to see if it is held
    return { kind: 'move', dir };
  }

  /** Call once an intent from want() has gone out. */
  sent(intent: DirIntent, now: number): void {
    if (this.queued && this.queued.intent.kind === intent.kind && this.queued.intent.dir === intent.dir) this.queued = null;
    if (intent.kind === 'move') this.lastStep = now;
  }
}
