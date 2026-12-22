import { describe, expect, it } from 'vitest';
import { Guide } from './guide';

describe('Guide', () => {
  it('shows one tip at a time, skipping what was already done', () => {
    const g = new Guide();
    expect(g.tip(false)).toContain('marcher');
    expect(g.did('agir')).toBe(true);
    expect(g.did('marcher')).toBe(true);
    expect(g.tip(false)).toContain('changer d’outil');
    expect(g.did('marcher')).toBe(false);
  });

  it('never names keys on a touch screen', () => {
    const g = new Guide();
    for (const id of ['marcher', 'agir', 'choisir', 'carnet'] as const) {
      expect(g.tip(true)).not.toContain('<kbd>');
      g.did(id);
    }
    expect(g.tip(true)).toBe('');
  });

  it('resumes from what was saved, and can start over', () => {
    const g = new Guide(['marcher', 'agir', 'choisir', 'carnet']);
    expect(g.tip(false)).toBe('');
    g.restart();
    expect(g.tip(false)).toContain('marcher');
    expect(new Guide(g.done).tip(false)).toContain('marcher');
  });
});
