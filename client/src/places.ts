/** A named area of the valley: a "lieu" marker of the map, in tiles. */
export interface Place {
  name: string;
  x: number;
  y: number;
  w: number;
  h: number;
}

const QUIET = 60_000; // ms before the same place is announced again

/**
 * Tells which place the player has just walked into. Where places overlap,
 * the first of the map's list wins, so the smaller ones come first.
 */
export class Places {
  private current: Place | null = null;
  private seen = new Map<Place, number>(); // when each was last left or announced

  constructor(private places: Place[]) {}

  at(x: number, y: number): Place | null {
    return this.places.find((p) => x >= p.x && y >= p.y && x < p.x + p.w && y < p.y + p.h) ?? null;
  }

  /** The name to announce now that the player stands at (x, y), if any. */
  enter(x: number, y: number, now: number): string | null {
    const place = this.at(x, y);
    if (place === this.current) return null;
    if (this.current) this.seen.set(this.current, now);
    this.current = place;
    if (!place) return null;
    const last = this.seen.get(place);
    this.seen.set(place, now);
    return last === undefined || now - last > QUIET ? place.name : null;
  }
}
