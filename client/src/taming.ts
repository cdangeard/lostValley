import { formatTime } from './clock';
import { itemLabel, type Content } from './content';
import type { BuildingView, CreatureView } from './net/protocol';

/**
 * Taming, as the player sees it: a card for the creature in front of them
 * that says what it is good for, the steps to win it over, where they are on
 * each one, and what they have in the bag that it eats.
 */

export type StepState = 'done' | 'now' | 'todo' | 'missing';

export interface TamingStep {
  text: string;
  state: StepState;
}

export interface DietLine {
  item: string;
  label: string;
  gain: number; // trust per meal
  have: number; // in the bag
  inHand: boolean;
}

export interface TamingCard {
  name: string;
  role: string; // e.g. "Compagnon"
  roleText: string; // what it does once tamed
  status: string; // one line: where things stand now
  steps: TamingStep[];
  trust?: { value: number; max: number };
  mood: string; // "A faim" or "Repue jusqu'à 14:30"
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
}

const ROLE: Record<string, [string, (c: Content, product?: string) => string]> = {
  production: ['Production', (c, p) => `Chaque matin après un jour où elle a mangé, elle laisse ${p ? itemLabel(p, c).toLowerCase() : 'quelque chose'} dans son abri.`],
  garde: ['Garde', () => 'Veille autour de sa tanière et attaque tout ce qui approche.'],
  compagnon: ['Compagnon', () => 'Te suit partout et se bat à tes côtés.'],
};

/** Whether a creature of this kind can be won over at all. */
export function tamable(kind: string, content: Content): boolean {
  return !!content.creatures[kind]?.apprivoisement;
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

export function dietLines(kind: string, ctx: Pick<TamingContext, 'bag' | 'selected' | 'content'>): DietLine[] {
  const regime = ctx.content.creatures[kind]?.apprivoisement?.regime ?? {};
  return Object.entries(regime)
    .sort((a, b) => b[1] - a[1])
    .map(([item, gain]) => ({ item, label: itemLabel(item, ctx.content), gain, have: ctx.bag[item] ?? 0, inHand: ctx.selected === item }));
}

/** Meals still needed to fill trust with the best food the player has (or the best there is). */
export function mealsLeft(v: CreatureView, diet: DietLine[], bonusPct = 0): number {
  const max = v.trustMax ?? 100;
  const left = max - (v.trust ?? 0);
  if (left <= 0 || diet.length === 0) return 0;
  const owned = diet.filter((d) => d.have > 0);
  const gain = Math.max(...(owned.length ? owned : diet).map((d) => d.gain)) * (100 + bonusPct) / 100;
  return Math.ceil(left / Math.max(1, Math.floor(gain)));
}

function moodOf(v: CreatureView): string {
  return v.sated ? `Repue jusqu'à ${formatTime(v.satedUntil ?? 0)}` : 'A faim';
}

function list(labels: string[]): string {
  if (labels.length <= 1) return labels[0] ?? '';
  return `${labels.slice(0, -1).join(', ')} ou ${labels[labels.length - 1]}`;
}

/** The card for creature v, or null when there is nothing to tame or tend. */
export function tamingCard(v: CreatureView, ctx: TamingContext): TamingCard | null {
  const def = ctx.content.creatures[v.kind];
  const tm = def?.apprivoisement;
  if (!def || !tm) return null;
  const [role, roleText] = ROLE[tm.role] ?? [tm.role, () => ''];
  const diet = dietLines(v.kind, ctx);
  const habitat = ctx.content.batiments[tm.habitat]?.nom ?? tm.habitat;
  const base = { name: def.nom, role, roleText: roleText(ctx.content, tm.produit), diet, mood: moodOf(v) };

  if (v.owner) {
    const mine = v.owner === ctx.me;
    const status = v.resting
      ? 'Épuisée : elle se repose jusqu’à demain.'
      : v.mode === 'suit'
        ? 'Te suit.'
        : `Reste près de son abri (${habitat}).`;
    let hint = '';
    if (!mine) hint = `Elle appartient à ${v.ownerName ?? 'quelqu’un d’autre'}.`;
    else if (diet.some((d) => d.inHand) && !v.sated) hint = 'E : la nourrir (la soigne un peu).';
    else if (tm.role === 'production') hint = v.sated ? 'Nourrie : elle produira demain matin.' : 'Nourris-la pour qu’elle produise demain.';
    else hint = v.mode === 'suit' ? 'E : la renvoyer à la maison.' : 'E : qu’elle te suive.';
    return { ...base, status: mine ? status : `À ${v.ownerName ?? 'quelqu’un'}.`, steps: [], hint };
  }

  const steps: TamingStep[] = [];
  const below = submitBelow(v, ctx.content);
  const calm = def.comportement === 'paisible' || !!v.submissive;
  if (below > 0) {
    steps.push({
      text: `L’affaiblir sans l’achever (sous ${below} PV)`,
      state: v.submissive ? 'done' : 'now',
    });
  }
  const trust = v.trust ?? 0;
  const max = v.trustMax ?? 100;
  const meals = mealsLeft(v, diet);
  steps.push({
    text: `La nourrir : ${list(diet.map((d) => d.label.toLowerCase()))}, un repas par heure${trust > 0 && meals > 0 ? ` (encore ${meals})` : ''}`,
    state: trust >= max ? 'done' : calm ? 'now' : 'todo',
  });
  const free = freeHabitat(tm.habitat, ctx.buildings, ctx.creatures);
  steps.push({ text: `Un abri libre dans ton domaine : ${habitat.toLowerCase()}`, state: free ? 'done' : 'missing' });

  let hint: string;
  const inHand = diet.find((d) => d.inHand);
  const inBag = diet.find((d) => d.have > 0);
  if (!calm) hint = 'Elle se défend : frappe-la doucement, sans la tuer. Ne la frappe plus une fois rendue.';
  else if (trust >= max && !free) hint = `Elle te fait confiance. Construis un abri (${habitat.toLowerCase()}) pour qu’elle te rejoigne.`;
  else if (v.sated) hint = `Elle n’a plus faim. Reviens vers ${formatTime(v.satedUntil ?? 0)}.`;
  else if (inHand) hint = `E : lui donner ${inHand.label.toLowerCase()}.`;
  else if (inBag) hint = `Prends ${inBag.label.toLowerCase()} en main (touches 1 à 9), puis E.`;
  else hint = `Il te faut de quoi la nourrir : ${list(diet.map((d) => d.label.toLowerCase()))}.`;
  if (calm && !free && trust < max) hint += ` Pense à l’abri : ${habitat.toLowerCase()}.`;

  const status = v.submissive ? 'Rendue : elle accepte la nourriture.' : calm ? 'Sauvage et paisible.' : 'Sauvage et hostile.';
  return { ...base, status, steps, trust: { value: trust, max }, hint };
}
