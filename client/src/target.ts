import type { Content } from './content';
import { nodeBlocks, nodeMature, type NodeInfo } from './nature';
import type { PlotView } from './net/protocol';
import { stepFoods, stepsOf } from './taming';

/** What stands on the tile the player faces, as far as the client knows. */
export interface TileInfo {
  resource?: NodeInfo;
  stele?: boolean; // an old standing stone with something carved on it
  plot?: PlotView;
  creature?: {
    kind: string;
    hostile: boolean;
    mine: boolean;
    owned?: boolean; // tamed, by anyone
    submissive?: boolean;
    sated?: boolean;
    mode?: string;
    step?: number; // wild: taming steps done
    other?: boolean; // wild: someone else is taming it
  };
  installHere?: boolean; // the building is a free habitat for the creature the player has out
  bag?: Record<string, number>; // what the player carries, to point at the right food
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

// What using each tool on a grown resource is called.
const TOOL_VERB: Record<string, string> = { hache: 'Couper', pioche: 'Miner', faux: 'Faucher' };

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
    const subdue = (content.creatures[t.creature.kind]?.apprivoisement?.soumission ?? 0) > 0;
    if (isTool && content.outils[item]?.combat) return { verb: subdue ? 'Frapper (sans l’achever)' : 'Frapper', tone: 'foe' };
    return { verb: '', tone: 'foe' };
  }
  if (t.villager) {
    return !isTool && item ? { verb: `Offrir à ${t.villager}`, tone: 'friend' } : { verb: `Parler à ${t.villager}`, tone: 'friend' };
  }
  if (t.creature) {
    const c = t.creature;
    const tm = content.creatures[c.kind]?.apprivoisement;
    const eats = !!tm?.regime?.[item];
    if (c.mine) {
      if (eats && !c.sated) return { verb: 'Nourrir', tone: 'friend' };
      if (c.mode === 'maison') return { verb: 'La reprendre avec toi', tone: 'friend' };
      return { verb: '', tone: 'friend' };
    }
    if (c.owned || !tm) return { verb: '', tone: 'friend' };
    if (c.other) return { verb: 'Quelqu’un l’apprivoise déjà', tone: 'blocked' };
    const steps = stepsOf(c.kind, content);
    const at = c.step ?? 0;
    if (at >= steps.length) return { verb: 'Capturer dans une carte', tone: 'harvest' };
    const step = steps[at];
    const label = (f: string) => (content.objets[f] ?? f).toLowerCase();
    if (step.type === 'nourrir') {
      const foods = stepFoods(c.kind, step, content);
      if (foods.includes(item)) return { verb: 'Nourrir', tone: 'friend' };
      const food = foods.find((f) => (t.bag?.[f] ?? 0) > 0);
      if (food) return { verb: `Prends ${label(food)} en main`, tone: 'blocked' };
      return { verb: `Elle veut : ${foods.map(label).join(', ')}`, tone: 'blocked' };
    }
    if (step.type === 'marcher') return { verb: 'Marche avec elle', tone: 'blocked' };
    if (step.type === 'boire') return { verb: 'Emmène-la boire', tone: 'blocked' };
    return { verb: '', tone: 'friend' };
  }
  // The pot opens its recipes, even with a dish in hand.
  if (t.building === 'marmite') return { verb: 'Cuisiner', tone: 'home' };
  // A dish is eaten whatever the player faces; food too, when it does some good.
  if (isDish) return { verb: 'Manger', tone: 'idle' };
  if (isFood && t.hurt) return { verb: 'Manger', tone: 'idle' };
  if (t.bed) return { verb: 'Dormir', tone: 'home' };
  if (t.chest) return { verb: 'Ouvrir le coffre', tone: 'home' };
  if (t.installHere) return { verb: 'Y installer ta créature', tone: 'home' };
  if (t.building) {
    const b = content.batiments[t.building]?.nom ?? t.building;
    return { verb: b, tone: 'home' };
  }
  if (ripe(t.plot)) return { verb: 'Récolter', tone: 'harvest' };
  const r = t.resource;
  const def = r ? content.nature?.[r.kind] : undefined;
  // Berries, mushrooms and flowers are picked by hand, whatever is held.
  if (r && def && def.outil === '' && nodeMature(r, content)) return { verb: 'Cueillir', tone: 'harvest' };
  if (t.stele) return { verb: 'Lire la stèle', tone: 'home' };

  if (isSeed) {
    return t.plot?.state === 'labour' ? { verb: 'Semer', tone: 'work' } : { verb: '', tone: 'idle' };
  }
  if (isFood) return { verb: 'Manger', tone: 'idle' };
  if (!isTool) return { verb: '', tone: t.resource || t.plot ? 'blocked' : 'none' };

  if (item === 'arrosoir' && t.water) return { verb: 'Remplir', tone: 'work' };
  if (r && def) {
    const verb = TOOL_VERB[def.outil] ?? 'Récolter';
    if (r.depleted && def.souche && item === 'pioche') return { verb: 'Dessoucher', tone: 'work' };
    if (r.depleted && def.arracher && item === def.arracher) return { verb: 'Arracher', tone: 'work' };
    if (!r.depleted && !nodeMature(r, content)) {
      // Young: its own tool or its clearing tool pulls it out; the scythe cuts what is still soft.
      const blocks = nodeBlocks(r, content);
      if ((def.outil && item === def.outil) || item === def.arracher || (item === 'faux' && !blocks)) {
        return { verb: 'Arracher la pousse', tone: 'work' };
      }
      if (blocks) {
        const tool = def.outil || def.arracher || '';
        return { verb: tool ? `Il faut : ${name(tool)}` : '', tone: 'blocked' };
      }
    } else if (!r.depleted && def.outil) {
      return def.outil === item ? { verb, tone: 'work' } : { verb: `Il faut : ${name(def.outil)}`, tone: 'blocked' };
    }
    if (nodeBlocks(r, content)) return { verb: '', tone: 'blocked' };
  }
  const p = t.plot;
  switch (item) {
    case 'houe':
      return !p && !r && !t.stele && t.cultivable ? { verb: 'Labourer', tone: 'work' } : { verb: '', tone: p ? 'idle' : 'none' };
    case 'arrosoir':
      return p && !p.watered && (p.state === 'labour' || p.state === 'culture')
        ? { verb: 'Arroser', tone: 'work' }
        : { verb: '', tone: p ? 'idle' : 'none' };
    case 'faux':
      return p && (p.state === 'friche' || p.state === 'fane') ? { verb: 'Nettoyer', tone: 'work' } : { verb: '', tone: p ? 'idle' : 'none' };
  }
  return { verb: '', tone: p ? 'idle' : 'none' };
}
