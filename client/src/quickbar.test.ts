import { describe, expect, it } from 'vitest';
import { QuickBar } from './quickbar';

describe('QuickBar', () => {
  it('keeps each item on its key when others run out', () => {
    const bar = new QuickBar();
    bar.update(['a', 'b', 'c'], 4);
    expect(bar.items).toEqual(['a', 'b', 'c', null]);
    bar.update(['a', 'c'], 4);
    expect(bar.items).toEqual(['a', null, 'c', null]);
  });

  it('gives a freed slot to an item that was waiting in the bag', () => {
    const bar = new QuickBar();
    bar.update(['a', 'b', 'c'], 2);
    expect(bar.items).toEqual(['a', 'b']);
    bar.update(['b', 'c'], 2);
    expect(bar.items).toEqual(['c', 'b']);
  });

  it('replaces the slot used longest ago when the bar is full', () => {
    const bar = new QuickBar();
    bar.update(['a', 'b', 'c'], 3);
    bar.touch('a');
    bar.touch('c');
    bar.touch('b');
    expect(bar.put('d')).toBe(0);
    expect(bar.items).toEqual(['d', 'b', 'c']);
    expect(bar.put('b')).toBe(1);
  });

  it('restores saved slots, dropping what is gone and duplicates', () => {
    const bar = new QuickBar(['x', 'b', 'b']);
    bar.update(['a', 'b'], 3);
    expect(bar.items).toEqual(['a', 'b', null]);
  });

  it('copes with no room at all', () => {
    const bar = new QuickBar();
    bar.update(['a'], 0);
    expect(bar.put('a')).toBe(-1);
  });
});
