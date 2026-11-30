import { describe, expect, it } from 'vitest';
import raw from '../../assets/data/contenu.json';
import type { Content } from './content';
import { describe as hint } from './target';

const content = raw as Content;
const tools = ['houe', 'arrosoir', 'faux', 'hache', 'pioche'];

describe('target hint', () => {
  it('names the right tool for a resource', () => {
    expect(hint({ resource: { kind: 'arbre', stage: 3, depleted: false } }, 'hache', tools, content)).toEqual({ verb: 'Couper', tone: 'work' });
    expect(hint({ resource: { kind: 'arbre', stage: 3, depleted: false } }, 'houe', tools, content).tone).toBe('blocked');
    expect(hint({ resource: { kind: 'arbre', stage: 3, depleted: true } }, 'pioche', tools, content).verb).toBe('Dessoucher');
  });

  it('follows the farming cycle', () => {
    expect(hint({ cultivable: true }, 'houe', tools, content).verb).toBe('Labourer');
    expect(hint({ plot: { x: 0, y: 0, state: 'labour' } }, 'graine-navet', tools, content).verb).toBe('Semer');
    expect(hint({ plot: { x: 0, y: 0, state: 'culture', growth: 0, days: 3 } }, 'arrosoir', tools, content).verb).toBe('Arroser');
    expect(hint({ plot: { x: 0, y: 0, state: 'culture', growth: 3, days: 3 } }, 'houe', tools, content)).toEqual({ verb: 'Récolter', tone: 'harvest' });
    expect(hint({ water: true }, 'arrosoir', tools, content).verb).toBe('Remplir');
  });

  it('puts creatures and people first', () => {
    expect(hint({ creature: { kind: 'rongeur-racine', hostile: true, mine: false } }, 'hache', tools, content).verb).toBe('Frapper');
    expect(hint({ villager: 'Bram' }, 'hache', tools, content).verb).toBe('Parler à Bram');
    expect(hint({ villager: 'Bram' }, 'navet', tools, content).verb).toBe('Offrir à Bram');
    expect(hint({ bed: true }, 'houe', tools, content).verb).toBe('Dormir');
  });

  it('eats food before anything at home when hurt', () => {
    expect(hint({ bed: true, hurt: true }, 'ration', tools, content).verb).toBe('Manger');
    expect(hint({ bed: true }, 'ration', tools, content).verb).toBe('Dormir');
  });
});

describe('cooking hints', () => {
  it('cooks at the pot and eats dishes anywhere', () => {
    expect(hint({ building: 'marmite' }, 'soupe-de-navet', tools, content)).toEqual({ verb: 'Cuisiner', tone: 'home' });
    expect(hint({ bed: true }, 'soupe-de-navet', tools, content).verb).toBe('Manger');
  });
});

describe('wild nature hints', () => {
  it('picks berries by hand, whatever is held', () => {
    const bush = { kind: 'buisson-baies', stage: 2, depleted: false };
    expect(hint({ resource: bush }, 'hache', tools, content)).toEqual({ verb: 'Cueillir', tone: 'harvest' });
    expect(hint({ resource: bush }, '', tools, content).verb).toBe('Cueillir');
    expect(hint({ resource: { ...bush, depleted: true } }, 'hache', tools, content).verb).toBe('Arracher');
    expect(hint({ resource: { ...bush, depleted: true } }, 'pioche', tools, content).verb).toBe('Dessoucher');
  });

  it('pulls young plants out', () => {
    expect(hint({ resource: { kind: 'arbre', stage: 0, depleted: false } }, 'faux', tools, content).verb).toBe('Arracher la pousse');
    expect(hint({ resource: { kind: 'arbre', stage: 2, depleted: false } }, 'hache', tools, content).verb).toBe('Arracher la pousse');
    expect(hint({ resource: { kind: 'arbre', stage: 2, depleted: false } }, 'faux', tools, content).tone).toBe('blocked');
    expect(hint({ resource: { kind: 'sapin', stage: 3, depleted: false } }, 'hache', tools, content).verb).toBe('Couper');
  });

  it('reads old stones', () => {
    expect(hint({ stele: true }, 'houe', tools, content)).toEqual({ verb: 'Lire la stèle', tone: 'home' });
  });
});
