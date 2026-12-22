/** The part of assets/data/contenu.json the client uses: names, labels and costs. */
export interface Content {
  outils: Record<string, { nom: string; energie: number; combat?: { motif: string; degats: number; ticks: number } }>;
  cultures: Record<string, { nom: string; graine: string; jours: number; recolte: string; sauvage?: boolean; repousse?: number }>;
  objets: Record<string, string>;
  nourriture: Record<string, number>;
  creatures: Record<string, CreatureDef>;
  batiments: Record<string, BuildingDef>;
  villageois?: Record<string, VillagerDef>;
  romance?: RomanceRules;
  cuisine?: Record<string, DishDef>;
  nature?: Record<string, NatureDef>;
  apprivoisement?: { cartes: number; appetitMinutes: number };
  /** The Bois des Brumes: a player's sight in the mist, and a creature's. */
  brume?: { vue: number; vueMonstres: number };
}

/** A wild species: trees, rocks, grasses, bushes… (world.NatureDef). */
export interface NatureDef {
  nom: string;
  outil: string; // '' = picked by hand
  objet: string;
  souche?: boolean;
  disparait?: boolean;
  stades: number[]; // game hours of each young stage
  bloqueDes: number;
  arracher?: string;
}

/** A dish cooked at the pot: eating it heals, gives energy and a bonus until morning. */
export interface DishDef {
  ingredients: Record<string, number>;
  vie?: number;
  energie?: number;
  bonus?: Record<string, number>;
  description?: string;
}

export interface VillagerDef {
  nom: string;
  titre: string;
  texteArrivee?: string;
  aide: 'arroser' | 'reparer' | 'nourrir';
}

export interface RomanceRules {
  coeursMax: number;
  coeursRomance: number;
  joursAvantMariage: number;
  bouquet: string;
  pendentif: string;
  recettes: Record<string, Record<string, number>>;
}

export interface CreatureDef {
  nom: string;
  pv: number;
  faiblesse?: string;
  comportement?: string;
  nocturne?: boolean;
  apprivoisement?: {
    role: string;
    habitat: string;
    regime: Record<string, number>;
    produit?: string;
    soumission?: number;
    etapes?: import('./taming').TamingStepDef[];
    imite?: string[];
  };
}

export interface BuildingDef {
  nom: string;
  largeur: number;
  hauteur: number;
  cout: Record<string, number>;
  requiert?: string;
  description?: string;
}

export interface HotbarSlot {
  item: string; // what Use sends
  label: string;
  count?: number; // seeds and food
  kind: 'tool' | 'seed' | 'dish' | 'food' | 'treat';
}

/** What the bag holds that can be taken in hand: seeds, dishes, food, creature treats. */
export function usableItems(bag: Record<string, number>, content: Content): HotbarSlot[] {
  return buildHotbar([], bag, content);
}

/** Tools first (in the order the player carries them), then seeds, dishes, food, then what only creatures eat. */
export function buildHotbar(tools: string[], bag: Record<string, number>, content: Content): HotbarSlot[] {
  const slots: HotbarSlot[] = tools.map((t) => ({ item: t, label: content.outils[t]?.nom ?? t, kind: 'tool' }));
  const seeds = Object.values(content.cultures).map((c) => c.graine);
  for (const seed of seeds) {
    const n = bag[seed] ?? 0;
    if (n > 0) slots.push({ item: seed, label: itemLabel(seed, content), count: n, kind: 'seed' });
  }
  for (const dish of Object.keys(content.cuisine ?? {})) {
    const n = bag[dish] ?? 0;
    if (n > 0) slots.push({ item: dish, label: itemLabel(dish, content), count: n, kind: 'dish' });
  }
  for (const food of Object.keys(content.nourriture ?? {})) {
    const n = bag[food] ?? 0;
    if (n > 0) slots.push({ item: food, label: itemLabel(food, content), count: n, kind: 'food' });
  }
  const listed = new Set(slots.map((s) => s.item));
  for (const c of Object.values(content.creatures ?? {})) {
    for (const item of Object.keys(c.apprivoisement?.regime ?? {})) {
      const n = bag[item] ?? 0;
      if (n > 0 && !listed.has(item)) {
        listed.add(item);
        slots.push({ item, label: itemLabel(item, content), count: n, kind: 'treat' });
      }
    }
  }
  return slots;
}

export function itemLabel(item: string, content: Content): string {
  return content.objets[item] ?? item;
}

/** "20 Bois, 10 Pierre" */
export function costLabel(cost: Record<string, number>, content: Content): string {
  return Object.entries(cost)
    .map(([item, n]) => `${n} ${itemLabel(item, content)}`)
    .join(', ');
}

export type BuildState = 'ok' | 'locked' | 'poor';

/** Whether a building can be afforded and is unlocked, given what stands in the domain. */
export function buildState(def: BuildingDef, bag: Record<string, number>, built: Set<string>): BuildState {
  if (def.requiert && !built.has(def.requiert)) return 'locked';
  return Object.entries(def.cout).every(([item, n]) => (bag[item] ?? 0) >= n) ? 'ok' : 'poor';
}

/** What an item is for, in a short sentence. */
export function itemNote(item: string, content: Content): string {
  const dish = content.cuisine?.[item];
  if (dish) return dish.description ?? '';
  const crop = Object.values(content.cultures).find((c) => c.graine === item);
  if (crop) return `À semer sur une terre labourée. Mûrit en ${crop.jours} jours.`;
  const notes: string[] = [];
  const heal = content.nourriture?.[item] ?? 0;
  if (heal > 0) notes.push(`Se mange : +${heal} ${heal > 1 ? 'cœurs' : 'cœur'}.`);
  const fans = Object.values(content.creatures ?? {}).filter((c) => c.apprivoisement?.regime?.[item]);
  if (fans.length) notes.push(`Nourrit : ${fans.map((c) => c.nom.toLowerCase()).join(', ')}.`);
  if (Object.values(content.batiments).some((b) => b.cout[item])) notes.push('Sert à construire.');
  if (Object.values(content.cuisine ?? {}).some((d) => d.ingredients[item])) notes.push('Sert à cuisiner.');
  return notes.join(' ');
}
