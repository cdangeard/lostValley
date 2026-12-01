import { describe, expect, it } from 'vitest';
import raw from '../../assets/data/contenu.json';
import type { Content } from './content';
import type { BuildingView, CardView, CreatureView } from './net/protocol';
import { cardTitle, freeHabitat, dietLines, stepsOf, submitBelow, tamingCard, type TamingContext } from './taming';
import { describe as hint } from './target';

const content = raw as Content;
const tools = ['houe', 'arrosoir', 'faux', 'hache', 'pioche'];

const goat: CreatureView = { id: 1, kind: 'chevre-lichen', x: 0, y: 0, facing: 'down', hp: 6, maxHp: 6, peaceful: true };
const wolf: CreatureView = { id: 2, kind: 'loup-ronce', x: 0, y: 0, facing: 'down', hp: 9, maxHp: 9 };
const enclos: BuildingView = { id: 7, kind: 'enclos', x: 0, y: 0, w: 2, h: 2 };
const empty: CardView[] = [{}, {}, {}, {}, {}];

function ctx(over: Partial<TamingContext> = {}): TamingContext {
  return { me: 'ana', bag: {}, selected: '', content, buildings: [], creatures: [], cards: empty, ...over };
}

describe('taming card', () => {
  it('lists the steps of the goat, the first one to do now', () => {
    expect(stepsOf('chevre-lichen', content).map((s) => s.type)).toEqual(['nourrir', 'marcher', 'nourrir', 'boire']);
    const card = tamingCard(goat, ctx({ bag: { ble: 3 } }))!;
    expect(card.role).toBe('Production');
    expect(card.mimic).toBe('faucher, récolter');
    expect(card.steps.map((s) => s.state)).toEqual(['now', 'todo', 'todo', 'todo', 'todo']);
    expect(card.steps[0].text).toContain('blé');
    expect(card.steps[1].text).toBe('Marcher 10 cases avec elle');
    expect(card.steps[4].text).toBe('La capturer dans une carte');
    expect(card.hint).toContain('Prends blé en main');
    expect(card.progress).toEqual({ value: 0, max: 4 });
  });

  it('counts the tiles walked on the walking step', () => {
    const card = tamingCard({ ...goat, tamer: 'ana', step: 1, walked: 4, walkNeed: 9 }, ctx())!;
    expect(card.steps.map((s) => s.state)).toEqual(['done', 'now', 'todo', 'todo', 'todo']);
    expect(card.steps[1].text).toBe('Marcher 9 cases avec elle (4/9)');
    expect(card.hint).toContain('encore 5 cases');
    expect(card.status).toBe('Elle te suit.');
  });

  it('says to capture once every step is done, or that the cards are full', () => {
    const ready = { ...goat, tamer: 'ana', step: 4 };
    expect(tamingCard(ready, ctx())!.hint).toBe('E : la capturer dans une carte.');
    const full: CardView[] = Array.from({ length: 5 }, () => ({ kind: 'hibou-lanterne' }));
    const card = tamingCard(ready, ctx({ cards: full }))!;
    expect(card.steps[4].state).toBe('missing');
    expect(card.hint).toContain('pleines');
  });

  it('a hostile wolf must give in first, then only a ration will do', () => {
    expect(submitBelow(wolf, content)).toBe(4);
    const card = tamingCard(wolf, ctx())!;
    expect(card.steps[0]).toEqual({ text: 'L’affaiblir sans l’achever (sous 4 PV)', state: 'now' });
    expect(card.steps[1].state).toBe('todo');
    expect(card.hint).toContain('sans la tuer');
    const subdued = tamingCard({ ...wolf, hp: 3, submissive: true, step: 1, tamer: 'ana' }, ctx({ bag: { navet: 2, ration: 1 } }))!;
    expect(subdued.steps.map((s) => s.state).slice(0, 3)).toEqual(['done', 'now', 'todo']);
    expect(subdued.steps[1].text).toBe('Lui donner ration séchée');
    expect(subdued.hint).toContain('Prends ration séchée en main');
    expect(subdued.diet.filter((d) => d.wanted).map((d) => d.item)).toEqual(['ration']);
  });

  it('someone else taming it', () => {
    const card = tamingCard({ ...goat, tamer: 'bob', tamerName: 'Bob', step: 2 }, ctx())!;
    expect(card.hint).toContain('Bob');
  });

  it('a pen with someone in it is not free', () => {
    const tamed: CreatureView = { ...goat, id: 3, owner: 'bob', home: 7 };
    expect(freeHabitat('enclos', [enclos], [tamed])).toBe(false);
    expect(freeHabitat('enclos', [enclos], [])).toBe(true);
  });

  it('lists the diet, favourite first', () => {
    const diet = dietLines('chevre-lichen', { bag: { feve: 2 }, selected: '', content });
    expect(diet.map((d) => d.item)).toEqual(['ble', 'feve']);
    expect(diet[1].have).toBe(2);
  });

  it('own creatures: summoned, installed or fed', () => {
    const goatOut: CreatureView = { ...goat, owner: 'ana', mode: 'suit', card: 2 };
    const card = tamingCard(goatOut, ctx({ buildings: [enclos], creatures: [goatOut] }))!;
    expect(card.steps).toEqual([]);
    expect(card.status).toBe('Invoquée : elle t’accompagne.');
    expect(card.hint).toContain('l’y installer');
    expect(card.hint).toContain('Maj+2');
    const home = tamingCard({ ...goatOut, mode: 'maison', home: 7 }, ctx())!;
    expect(home.status).toContain('Installée');
  });

  it('card titles', () => {
    expect(cardTitle({}, 0, content)).toContain('vide');
    expect(cardTitle({ kind: 'loup-ronce', out: 'suit' }, 1, content)).toContain('Maj+2 : la rappeler');
    expect(cardTitle({ kind: 'loup-ronce' }, 1, content)).toContain('Imite : se battre, couper du bois');
  });
});

describe('taming hints', () => {
  it('points at the food the current step asks for', () => {
    const c = { kind: 'chevre-lichen', hostile: false, mine: false };
    expect(hint({ creature: c }, 'ble', tools, content)).toEqual({ verb: 'Nourrir', tone: 'friend' });
    expect(hint({ creature: c, bag: { feve: 1 } }, 'hache', tools, content).verb).toBe('Prends fève en main');
    expect(hint({ creature: c }, 'hache', tools, content).verb).toContain('Elle veut');
    expect(hint({ creature: { ...c, step: 1 } }, 'ble', tools, content).verb).toBe('Marche avec elle');
    expect(hint({ creature: { ...c, step: 3 } }, '', tools, content).verb).toBe('Emmène-la boire');
    expect(hint({ creature: { ...c, step: 4 } }, '', tools, content)).toEqual({ verb: 'Capturer dans une carte', tone: 'harvest' });
  });

  it('warns not to finish a creature that can be tamed', () => {
    expect(hint({ creature: { kind: 'loup-ronce', hostile: true, mine: false } }, 'hache', tools, content).verb).toBe('Frapper (sans l’achever)');
  });

  it('your own installed creature comes along; a free habitat takes the one out', () => {
    expect(hint({ creature: { kind: 'chevre-lichen', hostile: false, mine: true, mode: 'maison' } }, 'hache', tools, content).verb).toBe('La reprendre avec toi');
    expect(hint({ building: 'enclos', installHere: true }, '', tools, content).verb).toBe('Y installer ta créature');
  });
});
