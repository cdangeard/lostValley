import type { Content } from './content';
import type { PlotView } from './net/protocol';

/** What stands on the tile the player faces, as far as the client knows. */
export interface TileInfo {
  resource?: { kind: string; depleted: boolean };
  plot?: PlotView;
  creature?: { kind: string; hostile: boolean; mine: boolean };
  villager?: string; // display name
  building?: string; // kind
  bed?: boolean;
  chest?: boolean;
  water?: boolean;
  cultivable?: boolean;
  hurt?: boolean; // the player is below full health
}

/** How the target tile is drawn: the colour family of the highlight and hint. */
export type Tone = 'none' | 'idle' | 'work' | 'harvest' | 'foe' | 'friend' | 'home' | 'blocked';

export interface Hint {
  verb: string; // what E will do, e.g. "Couper"; '' when nothing
  tone: Tone;
}

// Which tool works each resource, and what it is called doing it.
const RESOURCE_TOOL: Record<string, [tool: string, verb: string]> = {
  arbre: ['hache', 'Couper'],
  rocher: ['pioche', 'Miner'],
  herbes: ['faux', 'Faucher'],
};

/** Whether a plot can be harvested now. */
export function ripe(plot: PlotView | undefined): boolean {
  return plot?.state === 'culture' && (plot.growth ?? 0) >= (plot.days ?? 1);
}

/**
 * A guess, mirroring the server's order of checks (world.Domain.use), of what
 * pressing E with `item` will do to the faced tile. The server decides; this
 * only tells the player what to expect.
 */
export function describe(t: TileInfo, item: string, tools: string[], content: Content): Hint {
  const isTool = tools.includes(item);
  const isSeed = Object.values(content.cultures).some((c) => c.graine === item);
  const isFood = (content.nourriture?.[item] ?? 0) > 0;
  const isDish = !!content.cuisine?.[item];
  const name = (k: string) => content.outils[k]?.nom ?? k;

  if (t.creature?.hostile) {
    return isTool && content.outils[item]?.combat ? { verb: 'Frapper', tone: 'foe' } : { verb: '', tone: 'foe' };
  }
  if (t.villager) {
    return !isTool && item ? { verb: `Offrir à ${t.villager}`, tone: 'friend' } : { verb: `Parler à ${t.villager}`, tone: 'friend' };
  }
  if (t.creature) {
    const def = content.creatures[t.creature.kind];
    if (t.creature.mine) return { verb: 'Suivre / rester', tone: 'friend' };
    if (def?.apprivoisement?.regime?.[item]) return { verb: 'Nourrir', tone: 'friend' };
    return { verb: '', tone: 'friend' };
  }
  // The pot opens its recipes, even with a dish in hand.
  if (t.building === 'marmite') return { verb: 'Cuisiner', tone: 'home' };
  // A dish is eaten whatever the player faces; food too, when it does some good.
  if (isDish) return { verb: 'Manger', tone: 'idle' };
  if (isFood && t.hurt) return { verb: 'Manger', tone: 'idle' };
  if (t.bed) return { verb: 'Dormir', tone: 'home' };
  if (t.chest) return { verb: 'Ouvrir le coffre', tone: 'home' };
  if (t.building) {
    const b = content.batiments[t.building]?.nom ?? t.building;
    return { verb: b, tone: 'home' };
  }
  if (ripe(t.plot)) return { verb: 'Récolter', tone: 'harvest' };

  if (isSeed) {
    return t.plot?.state === 'labour' ? { verb: 'Semer', tone: 'work' } : { verb: '', tone: 'idle' };
  }
  if (isFood) return { verb: 'Manger', tone: 'idle' };
  if (!isTool) return { verb: '', tone: t.resource || t.plot ? 'blocked' : 'none' };

  if (item === 'arrosoir' && t.water) return { verb: 'Remplir', tone: 'work' };
  const r = t.resource;
  if (r && r.depleted && r.kind === 'arbre') {
    return item === 'pioche' ? { verb: 'Dessoucher', tone: 'work' } : { verb: '', tone: 'blocked' };
  }
  if (r && !r.depleted) {
    const [tool, verb] = RESOURCE_TOOL[r.kind] ?? ['', ''];
    return tool === item ? { verb, tone: 'work' } : { verb: `Il faut : ${name(tool)}`, tone: 'blocked' };
  }
  const p = t.plot;
  switch (item) {
    case 'houe':
      return !p && !r && t.cultivable ? { verb: 'Labourer', tone: 'work' } : { verb: '', tone: p ? 'idle' : 'none' };
    case 'arrosoir':
      return p && !p.watered && (p.state === 'labour' || p.state === 'culture')
        ? { verb: 'Arroser', tone: 'work' }
        : { verb: '', tone: p ? 'idle' : 'none' };
    case 'faux':
      return p && (p.state === 'friche' || p.state === 'fane') ? { verb: 'Nettoyer', tone: 'work' } : { verb: '', tone: p ? 'idle' : 'none' };
  }
  return { verb: '', tone: p ? 'idle' : 'none' };
}
