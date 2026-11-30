import { describe, expect, it } from 'vitest';
import raw from '../../assets/data/contenu.json';
import { buildHotbar, type Content } from './content';
import { effectLabel, rareItems, recipeBook } from './cooking';

const content = raw as Content;

describe('recipe book', () => {
  it('lists every dish, ready ones first', () => {
    const book = recipeBook(content, { ble: 3 });
    expect(book).toHaveLength(Object.keys(content.cuisine!).length);
    expect(book[0]).toMatchObject({ dish: 'galette-de-ble', ready: true, name: 'Galette de blé' });
    expect(book.slice(1).every((l) => !l.ready)).toBe(true);
  });

  it('keeps rare recipes secret until the rare ingredient is in hand', () => {
    expect(rareItems(content).has('navet-lune')).toBe(true);
    const secret = recipeBook(content, {}).find((l) => l.dish === 'soupe-de-lune')!;
    expect(secret).toMatchObject({ secret: true, name: '???', effect: '' });
    const known = recipeBook(content, { 'navet-lune': 1 }).find((l) => l.dish === 'soupe-de-lune')!;
    expect(known).toMatchObject({ secret: false, name: 'Soupe de lune' });
    expect(recipeBook(content, {}).at(-1)!.secret).toBe(true);
  });

  it('names every dish and ingredient', () => {
    for (const [dish, def] of Object.entries(content.cuisine!)) {
      expect(content.objets[dish]).toBeTruthy();
      for (const item of Object.keys(def.ingredients)) expect(content.objets[item]).toBeTruthy();
    }
  });

  it('says what a dish gives', () => {
    expect(effectLabel({ ingredients: {}, vie: 3, energie: 25 })).toBe('+3 cœurs · +25 énergie');
    expect(effectLabel({ ingredients: {}, energie: 20 })).toBe('+20 énergie');
  });

  it('puts dishes in the hotbar before raw food', () => {
    const bar = buildHotbar(['houe'], { navet: 2, 'soupe-de-navet': 1 }, content);
    expect(bar.map((s) => s.kind)).toEqual(['tool', 'dish', 'food']);
  });
});
