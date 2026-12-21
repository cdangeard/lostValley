import { describe, expect, it, vi } from 'vitest';

vi.mock('phaser', () => ({ default: {} }));
import { ambient } from './sky';

const sum = (c: number[]) => c[0] + c[1] + c[2];

describe('ambient light', () => {
  it('leaves the colours alone at noon', () => {
    expect(ambient(12 * 60, false)).toEqual([255, 255, 255]);
  });

  it('is blue at night, warm at dusk, and the same at both ends of the day', () => {
    const night = ambient(23 * 60, false);
    expect(night[2]).toBeGreaterThan(night[0]);
    const dusk = ambient(18.8 * 60, false);
    expect(dusk[0]).toBeGreaterThan(dusk[2]);
    expect(ambient(0, false)).toEqual(ambient(24 * 60 - 0.01, false));
  });

  it('dims under the rain', () => {
    expect(sum(ambient(720, true))).toBeLessThan(sum(ambient(720, false)));
  });
});
