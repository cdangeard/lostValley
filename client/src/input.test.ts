import { describe, expect, it } from 'vitest';
import { BUFFER_MS, DirInput, TURN_HOLD_MS, WALK_GRACE_MS } from './input';

describe('DirInput', () => {
  it('a tap on a new direction only turns', () => {
    const i = new DirInput();
    i.press('left', 0, 'down');
    expect(i.want(0, 'down')).toEqual({ kind: 'face', dir: 'left' });
    i.sent({ kind: 'face', dir: 'left' }, 0);
    expect(i.want(50, 'left')).toBeNull();
    i.release('left');
    expect(i.want(500, 'left')).toBeNull();
  });

  it('holding after the turn walks', () => {
    const i = new DirInput();
    i.press('left', 0, 'down');
    i.sent(i.want(0, 'down')!, 0);
    expect(i.want(TURN_HOLD_MS - 1, 'left')).toBeNull();
    expect(i.want(TURN_HOLD_MS, 'left')).toEqual({ kind: 'move', dir: 'left' });
  });

  it('pressing the direction already faced steps at once', () => {
    const i = new DirInput();
    i.press('up', 0, 'up');
    expect(i.want(0, 'up')).toEqual({ kind: 'move', dir: 'up' });
  });

  it('while walking, a new direction walks without stopping to turn', () => {
    const i = new DirInput();
    i.press('right', 0, 'right');
    i.sent({ kind: 'move', dir: 'right' }, 0);
    i.press('down', WALK_GRACE_MS - 10, 'right');
    expect(i.want(WALK_GRACE_MS - 10, 'right')).toEqual({ kind: 'move', dir: 'down' });
  });

  it('keeps a quick tap made while busy, for a moment', () => {
    const i = new DirInput();
    i.press('left', 0, 'up');
    i.release('left');
    expect(i.want(BUFFER_MS - 1, 'up')).toEqual({ kind: 'face', dir: 'left' });
    expect(i.want(BUFFER_MS + 1, 'up')).toBeNull();
  });

  it('the last direction pressed wins, and releasing it falls back', () => {
    const i = new DirInput();
    i.press('up', 0, 'up');
    i.sent({ kind: 'move', dir: 'up' }, 0);
    i.press('left', 10, 'up');
    i.sent({ kind: 'move', dir: 'left' }, 10);
    expect(i.want(400, 'left')).toEqual({ kind: 'move', dir: 'left' });
    i.release('left');
    expect(i.want(500, 'left')).toEqual({ kind: 'move', dir: 'up' });
  });
});
