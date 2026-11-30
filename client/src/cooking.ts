import { itemLabel, type Content, type DishDef } from './content';

/** What the recipe book shows of a dish. */
export interface RecipeLine {
  dish: string;
  name: string; // "???" while it is a secret
  secret: boolean; // a rare recipe whose rare ingredient was never in hand
  ready: boolean; // the bag holds every ingredient
  ingredients: { item: string; label: string; need: number; have: number }[];
  effect: string; // "+25 énergie · +3 cœurs · …"
  description: string;
}

/** Items that only grow from mutated seeds: recipes using them start secret. */
export function rareItems(content: Content): Set<string> {
  return new Set(
    Object.values(content.cultures)
      .filter((c) => c.sauvage)
      .map((c) => c.recolte),
  );
}

/** The recipe book, easiest first: what can be cooked now, then the others, secrets last. */
export function recipeBook(content: Content, bag: Record<string, number>): RecipeLine[] {
  const rare = rareItems(content);
  const lines = Object.entries(content.cuisine ?? {}).map(([dish, def]) => {
    const ingredients = Object.entries(def.ingredients).map(([item, need]) => ({
      item,
      label: itemLabel(item, content),
      need,
      have: bag[item] ?? 0,
    }));
    const secret =
      (bag[dish] ?? 0) === 0 && ingredients.some((i) => rare.has(i.item) && i.have === 0);
    return {
      dish,
      name: secret ? '???' : itemLabel(dish, content),
      secret,
      ready: ingredients.every((i) => i.have >= i.need),
      ingredients,
      effect: secret ? '' : effectLabel(def),
      description: secret ? 'Il faudrait un ingrédient rare, né d’une graine qui a muté.' : def.description ?? '',
    };
  });
  const order = (l: RecipeLine) => (l.ready ? 0 : l.secret ? 2 : 1);
  return lines.sort((a, b) => order(a) - order(b));
}

/** "+3 cœurs · +25 énergie" */
export function effectLabel(def: DishDef): string {
  const parts: string[] = [];
  if (def.vie) parts.push(`+${def.vie} ${def.vie > 1 ? 'cœurs' : 'cœur'}`);
  if (def.energie) parts.push(`+${def.energie} énergie`);
  return parts.join(' · ');
}
