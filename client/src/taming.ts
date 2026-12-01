import { formatTime } from './clock';
import { itemLabel, type Content } from './content';
import type { BuildingView, CardView, CreatureView } from './net/protocol';

/**
 * Taming, as the player sees it: a card for the creature in front of them
 * that says what it is good for, the steps to win it over (feed it, walk
 * with it, bring it to water…), where they are on each one, and what they
 * have in the bag that it eats. Once every step is done, E captures it into
 * one of the player's creature cards.
 */

export type StepState = 'done' | 'now' | 'todo' | 'missing';

export interface TamingStep {
  text: string;
  state: StepState;
}

export interface DietLine {
  item: string;
  label: string;
  have: number; // in the bag
  inHand: boolean;
  wanted: boolean; // what the current feeding step asks for
}

export interface TamingCard {
  name: string;
  role: string; // e.g. "Compagnon"
  roleText: string; // what it does once installed or summoned
  mimic: string; // what it copies once summoned, e.g. "faucher, récolter"
  status: string; // one line: where things stand now
  steps: TamingStep[];
  progress?: { value: number; max: number }; // steps done
  mood: string; // "A faim" or "Repue jusqu'à 14:30"; '' when it does not matter
  diet: DietLine[];
  hint: string; // what to do next, in a sentence
}

export interface TamingContext {
  me: string;
  bag: Record<string, number>;
  selected: string;
  content: Content;
  buildings: BuildingView[];
  creatures: CreatureView[];
  cards: CardView[];
}

/** One step of a species' taming, as in contenu.json. */
export interface TamingStepDef {
  type: 'soumettre' | 'nourrir' | 'marcher' | 'boire';
  aliments?: string[];
  cases?: number;
}

const ROLE: Record<string, [string, (c: Content, product?: string) => string]> = {
  production: ['Production', (c, p) => `Installée dans son abri et nourrie, elle y laisse ${p ? itemLabel(p, c).toLowerCase() : 'quelque chose'} chaque matin.`],
  garde: ['Garde', () => 'Installé dans sa tanière, il attaque tout ce qui approche.'],
  compagnon: ['Compagnon', () => 'Invoquée, elle se bat à tes côtés.'],
};

/** What a summoned creature takes over from its player, as the player reads it. */
export const MIMIC_LABEL: Record<string, string> = {
  labourer: 'labourer',
  arroser: 'arroser',
  semer: 'semer',
  recolter: 'récolter',
  faucher: 'faucher',
  couper: 'couper du bois',
  miner: 'miner',
  combattre: 'se battre',
};

/** Whether a creature of this kind can be won over at all. */
export function tamable(kind: string, content: Content): boolean {
  return !!content.creatures[kind]?.apprivoisement;
}

/** The steps of a species, with the default of old content: subdue (if needed), then feed. */
export function stepsOf(kind: string, content: Content): TamingStepDef[] {
  const tm = content.creatures[kind]?.apprivoisement;
  if (!tm) return [];
  if (tm.etapes?.length) return tm.etapes;
  return [...(tm.soumission ? [{ type: 'soumettre' as const }] : []), { type: 'nourrir' as const }];
}

/** Whether the domain has a habitat of that kind nobody lives in yet. */
export function freeHabitat(habitat: string, buildings: BuildingView[], creatures: CreatureView[]): boolean {
  const taken = new Set(creatures.filter((c) => c.owner && c.home).map((c) => c.home));
  return buildings.some((b) => b.kind === habitat && !taken.has(b.id));
}

/** The health below which a hostile species gives in, or 0 when it does not need to. */
export function submitBelow(v: CreatureView, content: Content): number {
  const s = content.creatures[v.kind]?.apprivoisement?.soumission ?? 0;
  return s > 0 ? Math.ceil(v.maxHp * s) : 0;
}

/** What a feeding step accepts: its own list, or the species' whole regime. */
export function stepFoods(kind: string, step: TamingStepDef | undefined, content: Content): string[] {
  const regime = content.creatures[kind]?.apprivoisement?.regime ?? {};
  if (step?.type === 'nourrir' && step.aliments?.length) return step.aliments;
  return Object.entries(regime)
    .sort((a, b) => b[1] - a[1])
    .map(([item]) => item);
}

export function dietLines(kind: string, ctx: Pick<TamingContext, 'bag' | 'selected' | 'content'>, step?: TamingStepDef): DietLine[] {
  const wanted = new Set(step?.type === 'nourrir' ? stepFoods(kind, step, ctx.content) : []);
  return stepFoods(kind, undefined, ctx.content).map((item) => ({
    item,
    label: itemLabel(item, ctx.content),
    have: ctx.bag[item] ?? 0,
    inHand: ctx.selected === item,
    wanted: wanted.has(item),
  }));
}

function list(labels: string[]): string {
  if (labels.length <= 1) return labels[0] ?? '';
  return `${labels.slice(0, -1).join(', ')} ou ${labels[labels.length - 1]}`;
}

function stepText(kind: string, s: TamingStepDef, v: CreatureView, now: boolean, content: Content): string {
  switch (s.type) {
    case 'soumettre':
      return `L’affaiblir sans l’achever (sous ${submitBelow(v, content)} PV)`;
    case 'nourrir':
      return `Lui donner ${list(stepFoods(kind, s, content).map((f) => itemLabel(f, content).toLowerCase()))}`;
    case 'marcher': {
      const need = (now && v.walkNeed) || s.cases || 0;
      return `Marcher ${need} cases avec elle${now ? ` (${v.walked ?? 0}/${need})` : ''}`;
    }
    case 'boire':
      return 'L’emmener boire au bord de l’eau';
  }
}

/** The card for creature v, or null when there is nothing to tame or tend. */
export function tamingCard(v: CreatureView, ctx: TamingContext): TamingCard | null {
  const def = ctx.content.creatures[v.kind];
  const tm = def?.apprivoisement;
  if (!def || !tm) return null;
  const [role, roleText] = ROLE[tm.role] ?? [tm.role, () => ''];
  const habitat = ctx.content.batiments[tm.habitat]?.nom ?? tm.habitat;
  const mimic = (tm.imite ?? []).map((m) => MIMIC_LABEL[m] ?? m).join(', ');
  const base = { name: def.nom, role, roleText: roleText(ctx.content, tm.produit), mimic };

  if (v.owner) {
    const mine = v.owner === ctx.me;
    const diet = dietLines(v.kind, ctx);
    const mood = v.sated ? `Repue jusqu'à ${formatTime(v.satedUntil ?? 0)}` : 'A faim';
    const status = v.resting
      ? 'Épuisée : elle se repose jusqu’à demain.'
      : v.mode === 'suit'
        ? v.job
          ? `Invoquée : elle continue à ${MIMIC_LABEL[v.job] ?? v.job} autour de toi.`
          : 'Invoquée : elle t’accompagne.'
        : `Installée dans son abri (${habitat.toLowerCase()}).`;
    let hint = '';
    const key = `Maj+${v.card ?? '?'}`;
    if (!mine) hint = `Elle appartient à ${v.ownerName ?? 'quelqu’un d’autre'}.`;
    else if (diet.some((d) => d.inHand) && !v.sated) hint = 'E : la nourrir (la soigne un peu).';
    else if (v.mode === 'suit') {
      hint =
        tm.role !== 'compagnon' && freeHabitat(tm.habitat, ctx.buildings, ctx.creatures)
          ? `E face à ${habitat.toLowerCase()} : l’y installer. ${key} : la rappeler dans sa carte.`
          : `${key} : la rappeler dans sa carte.`;
    } else if (tm.role === 'production') hint = v.sated || v.fed ? 'Nourrie : elle produira demain matin.' : 'Nourris-la pour qu’elle produise demain.';
    else hint = `E ou ${key} : la reprendre avec toi.`;
    return { ...base, status: mine ? status : `À ${v.ownerName ?? 'quelqu’un'}.`, steps: [], diet, mood, hint };
  }

  const defs = stepsOf(v.kind, ctx.content);
  const at = v.step ?? 0;
  const calm = def.comportement === 'paisible' || !!v.submissive;
  const other = v.tamer && v.tamer !== ctx.me;
  const steps: TamingStep[] = defs.map((s, i) => ({
    text: stepText(v.kind, s, v, i === at, ctx.content),
    state: i < at ? 'done' : i === at && (calm || s.type === 'soumettre') ? 'now' : 'todo',
  }));
  const freeCard = ctx.cards.some((c) => !c.kind) || ctx.cards.length === 0;
  const done = at >= defs.length;
  steps.push({ text: 'La capturer dans une carte', state: done ? (freeCard ? 'now' : 'missing') : 'todo' });

  const current = defs[at];
  const diet = dietLines(v.kind, ctx, current);
  let hint: string;
  if (other) hint = `${v.tamerName ?? 'Quelqu’un'} est en train de l’apprivoiser.`;
  else if (!calm) hint = 'Elle se défend : frappe-la doucement, sans la tuer. Ne la frappe plus une fois rendue.';
  else if (done) hint = freeCard ? 'E : la capturer dans une carte.' : `Tes ${ctx.cards.length} cartes sont pleines : relâches-en une (clic droit sur la carte).`;
  else if (current?.type === 'nourrir') {
    const wanted = diet.filter((d) => d.wanted);
    const inHand = wanted.find((d) => d.inHand);
    const inBag = wanted.find((d) => d.have > 0);
    if (inHand) hint = `E : lui donner ${inHand.label.toLowerCase()}.`;
    else if (inBag) hint = `Prends ${inBag.label.toLowerCase()} en main (touches 1 à 9), puis E.`;
    else hint = `Il te faut de quoi la nourrir : ${list(wanted.map((d) => d.label.toLowerCase()))}.`;
  } else if (current?.type === 'marcher') {
    const need = v.walkNeed ?? current.cases ?? 0;
    hint = `Elle te suit : marche encore ${Math.max(0, need - (v.walked ?? 0))} cases, sans t’éloigner d’elle.`;
  } else if (current?.type === 'boire') hint = 'Elle te suit : emmène-la au bord d’une rivière ou d’un étang.';
  else hint = '';
  if (at > 0 && !other && !done && calm) hint += ' Ne la frappe pas, elle oublierait tout.';

  const status = other
    ? `Suit ${v.tamerName ?? 'quelqu’un'}.`
    : v.tamer
      ? 'Elle te suit.'
      : v.submissive
        ? 'Rendue : elle accepte la nourriture.'
        : calm
          ? 'Sauvage et paisible.'
          : 'Sauvage et hostile.';
  return { ...base, status, steps, progress: { value: Math.min(at, defs.length), max: defs.length }, diet, mood: '', hint };
}

/** What the cards bar shows on one slot. */
export function cardTitle(card: CardView, slot: number, content: Content): string {
  if (!card.kind) return `Carte ${slot + 1} : vide. Apprivoise une créature pour l’y capturer.`;
  const name = content.creatures[card.kind]?.nom ?? card.kind;
  const where = card.resting
    ? 'épuisée jusqu’à demain'
    : card.out === 'suit'
      ? 'invoquée'
      : card.out === 'maison'
        ? 'installée dans son abri'
        : 'dans sa carte';
  const mimic = (content.creatures[card.kind]?.apprivoisement?.imite ?? []).map((m) => MIMIC_LABEL[m] ?? m).join(', ');
  return `${name} (${where}). Maj+${slot + 1} : ${card.out === 'suit' ? 'la rappeler' : 'l’invoquer'}.${mimic ? ` Imite : ${mimic}.` : ''} Clic droit : relâcher.`;
}
