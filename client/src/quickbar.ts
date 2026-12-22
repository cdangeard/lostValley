/** The bar always has nine slots, one per number key. */
export const BAR_SLOTS = 9;

/**
 * What sits in the slots after the tools. An item keeps its slot, hence its
 * key, for as long as the bag holds some. New items take the first free slot;
 * once the bar is full, the rest waits in the bag until the player takes it
 * in hand, which replaces the slot used longest ago.
 */
export class QuickBar {
  private slots: (string | null)[] = [];
  private recent: string[] = []; // least recently used first

  constructor(saved: (string | null)[] = []) {
    this.slots = [...saved];
  }

  get items(): readonly (string | null)[] {
    return this.slots;
  }

  /** Fits the slots to what the bag holds now. `size` is how many slots the tools leave. */
  update(usable: string[], size: number): void {
    const held = new Set(usable);
    const seen = new Set<string>();
    this.slots = Array.from({ length: Math.max(0, size) }, (_, i) => {
      const item = this.slots[i] ?? null;
      if (!item || !held.has(item) || seen.has(item)) return null;
      seen.add(item);
      return item;
    });
    for (const item of usable) {
      if (seen.has(item)) continue;
      const free = this.slots.indexOf(null);
      if (free < 0) break;
      this.slots[free] = item;
      seen.add(item);
    }
    this.recent = this.recent.filter((i) => seen.has(i));
  }

  /** Remembers that an item was taken in hand. */
  touch(item: string): void {
    this.recent = [...this.recent.filter((i) => i !== item), item];
  }

  /** Makes sure an item has a slot, and returns its index (-1 when there is no slot at all). */
  put(item: string): number {
    let at = this.slots.indexOf(item);
    if (at < 0) at = this.slots.indexOf(null);
    if (at < 0) {
      const age = (i: string | null) => this.recent.indexOf(i ?? '');
      at = this.slots.reduce((best, s, i) => (best < 0 || age(s) < age(this.slots[best]) ? i : best), -1);
    }
    if (at < 0) return -1;
    this.slots[at] = item;
    this.touch(item);
    return at;
  }
}
