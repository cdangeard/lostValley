import { describe, expect, it } from 'vitest';
import raw from '../../assets/data/contenu.json';
import type { Content } from './content';
import type { BuildingView, CreatureView } from './net/protocol';
import { freeHabitat, mealsLeft, dietLines, submitBelow, tamingCard, type TamingContext } from './taming';
import { describe as hint } from './target';

const content = raw as Content;
const tools = ['houe', 'arrosoir', 'faux', 'hache', 'pioche'];

const goat: CreatureView = { id: 1, kind: 'chevre-lichen', x: 0, y: 0, facing: 'down', hp: 6, maxHp: 6, peaceful: true, trust: 0, trustMax: 100 };
const wolf: CreatureView = { id: 2, kind: 'loup-ronce', x: 0, y: 0, facing: 'down', hp: 9, maxHp: 9, trust: 0, trustMax: 100 };
const enclos: BuildingView = { id: 7, kind: 'enclos', x: 0, y: 0, w: 2, h: 2 };

function ctx(over: Partial<TamingContext> = {}): TamingContext {
  return { me: 'ana', bag: {}, selected: '', content, buildings: [], creatures: [], ...over };
}

describe('taming card', () => {
  it('lists the steps of a peaceful creature and what is missing', () => {
    const card = tamingCard(goat, ctx({ bag: { ble: 3 } }))!;
    expect(card.role).toBe('Production');
    expect(card.steps.map((s) => s.state)).toEqual(['now', 'missing']);
    expect(card.steps[0].text).toContain('blé');
    expect(card.hint).toContain('Prends blé en main');
    expect(card.hint).toContain('enclos');
    expect(card.diet.find((d) => d.item === 'ble')?.have).toBe(3);
  });

  it('says to feed once the food is in hand and a pen is free', () => {
    const card = tamingCard({ ...goat, trust: 34 }, ctx({ bag: { ble: 3 }, selected: 'ble', buildings: [enclos] }))!;
    expect(card.steps.map((s) => s.state)).toEqual(['now', 'done']);
    expect(card.steps[0].text).toContain('encore 2');
    expect(card.hint).toBe('E : lui donner blé.');
    expect(card.trust).toEqual({ value: 34, max: 100 });
  });

  it('a hostile wolf must give in first', () => {
    expect(submitBelow(wolf, content)).toBe(4);
    const card = tamingCard(wolf, ctx())!;
    expect(card.steps[0]).toEqual({ text: 'L’affaiblir sans l’achever (sous 4 PV)', state: 'now' });
    expect(card.steps[1].state).toBe('todo');
    expect(card.hint).toContain('sans la tuer');
    const subdued = tamingCard({ ...wolf, hp: 3, submissive: true }, ctx())!;
    expect(subdued.steps.map((s) => s.state)).toEqual(['done', 'now', 'missing']);
  });

  it('a sated creature says when to come back', () => {
    const card = tamingCard({ ...goat, trust: 34, sated: true, satedUntil: 14 * 60 + 30 }, ctx({ selected: 'ble', bag: { ble: 1 }, buildings: [enclos] }))!;
    expect(card.mood).toBe('Repue jusqu\'à 14:30');
    expect(card.hint).toContain('14:30');
  });

  it('a pen with someone in it is not free', () => {
    const tamed: CreatureView = { ...goat, id: 3, owner: 'bob', home: 7, trustMax: undefined };
    expect(freeHabitat('enclos', [enclos], [tamed])).toBe(false);
    expect(freeHabitat('enclos', [enclos], [])).toBe(true);
  });

  it('counts the meals left with the best food in the bag', () => {
    const diet = dietLines('chevre-lichen', { bag: { feve: 2 }, selected: '', content });
    expect(mealsLeft(goat, diet)).toBe(5); // 100 / 20
    expect(mealsLeft(goat, dietLines('chevre-lichen', { bag: {}, selected: '', content }))).toBe(3); // 100 / 34
  });

  it('own creatures: follow, stay or feed', () => {
    const owl: CreatureView = { id: 4, kind: 'hibou-lanterne', x: 0, y: 0, facing: 'down', hp: 5, maxHp: 5, owner: 'ana', mode: 'suit' };
    const card = tamingCard(owl, ctx())!;
    expect(card.steps).toEqual([]);
    expect(card.status).toBe('Te suit.');
    expect(card.hint).toContain('renvoyer');
  });
});

describe('taming hints', () => {
  it('points at the food the creature eats', () => {
    const c = { kind: 'chevre-lichen', hostile: false, mine: false };
    expect(hint({ creature: c }, 'ble', tools, content)).toEqual({ verb: 'Nourrir (+34 confiance)', tone: 'friend' });
    expect(hint({ creature: c, bag: { feve: 1 } }, 'hache', tools, content).verb).toBe('Prends fève en main');
    expect(hint({ creature: c }, 'hache', tools, content).verb).toContain('Elle mange');
    expect(hint({ creature: { ...c, sated: true } }, 'ble', tools, content).tone).toBe('blocked');
  });

  it('warns not to finish a creature that can be tamed', () => {
    expect(hint({ creature: { kind: 'loup-ronce', hostile: true, mine: false } }, 'hache', tools, content).verb).toBe('Frapper (sans l’achever)');
  });

  it('tells follow from stay on your own creature', () => {
    expect(hint({ creature: { kind: 'hibou-lanterne', hostile: false, mine: true, mode: 'suit' } }, 'hache', tools, content).verb).toBe('Renvoyer à la maison');
    expect(hint({ creature: { kind: 'hibou-lanterne', hostile: false, mine: true, mode: 'maison' } }, 'hache', tools, content).verb).toBe('Me suivre');
  });
});
