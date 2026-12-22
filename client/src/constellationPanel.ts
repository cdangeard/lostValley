import { iconUrl } from './icons';
import type { ProgressView } from './net/protocol';
import {
  canRefund, graph, isKeystoneMod, matches, modLabel, nodeIcon, pathTo, REGIONS, sumMods, TYPE_LABEL,
  type Constellation, type Graph, type TalentNode,
} from './talents';

const SVG = 'http://www.w3.org/2000/svg';
const RADIUS: Record<string, number> = { coeur: 17, petit: 9, notable: 14, angulaire: 19 };
const ICON: Record<string, number> = { coeur: 18, petit: 12, notable: 17, angulaire: 20 };
const VIEW = 960; // units of the viewBox, a square around the centre
const MIN_ZOOM = 0.5;
const MAX_ZOOM = 3.5;
const WHOLE = 0.54; // zoom that shows the whole tree
const FAR = 0.8; // under this zoom only the big shapes are drawn
const NEAR = 1.4; // over this one, icons are drawn with crisp pixels

function el<K extends keyof SVGElementTagNameMap>(tag: K, attrs: Record<string, string | number>): SVGElementTagNameMap[K] {
  const e = document.createElementNS(SVG, tag);
  for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, String(v));
  return e;
}

/** A point at distance r from the heart, in a branch's direction. */
function toward(region: string, r: number): { x: number; y: number } {
  const a = ((REGIONS[region]?.angle ?? 0) * Math.PI) / 180;
  return { x: r * Math.cos(a), y: r * Math.sin(a) };
}

/** Small nodes are round, notable ones octagonal, keystones diamonds. */
function outline(n: TalentNode): SVGElement {
  const r = RADIUS[n.type];
  if (n.type === 'petit' || n.type === 'coeur') return el('circle', { r });
  const sides = n.type === 'notable' ? 8 : 4;
  const turn = n.type === 'notable' ? Math.PI / 8 : 0;
  const pts = Array.from({ length: sides }, (_, i) => {
    const a = turn + (i * 2 * Math.PI) / sides;
    const k = n.type === 'angulaire' ? r * 1.25 : r;
    return `${(k * Math.cos(a)).toFixed(1)},${(k * Math.sin(a)).toFixed(1)}`;
  });
  return el('polygon', { points: pts.join(' ') });
}

/**
 * The talent screen: the whole constellation in SVG, zoomed with the wheel or
 * the buttons and moved by dragging. A click takes a node next to the taken
 * ones; on a farther node it shows the way there, to take in one go. A right
 * click (or shift + click) gives a node back.
 */
export class ConstellationPanel {
  /** What the taken talents add up to. */
  mods: Record<string, number> = {};

  private readonly root = document.getElementById('talents')!;
  private readonly g: Graph;
  private readonly svg = el('svg', { viewBox: `${-VIEW / 2} ${-VIEW / 2} ${VIEW} ${VIEW}`, role: 'img', 'aria-label': 'Constellation des Racines' });
  private readonly world = el('g', {});
  private readonly head = document.createElement('div');
  private readonly branches = document.createElement('div');
  private readonly bonus = document.createElement('div');
  private readonly found = document.createElement('div');
  private readonly search = document.createElement('input');
  private readonly tip = document.createElement('div');
  private readonly nodeEls = new Map<string, SVGGElement>();
  private readonly linkEls: { a: string; b: string; line: SVGLineElement }[] = [];
  private progress: ProgressView = { level: 1, xp: 0, levelXp: 0, nextXp: 0, points: 0, talents: [] };
  private taken = new Set<string>();
  private zoom = 1;
  private pan = { x: 0, y: 0 };
  private drag: { x: number; y: number; px: number; py: number; moved: boolean } | null = null;
  private hover: string | null = null;
  private picked: string | null = null; // the far node whose way is shown

  constructor(
    data: Constellation,
    private readonly onTake: (ids: string[]) => void,
    private readonly onRefund: (id: string) => void,
    private readonly onClose: () => void,
  ) {
    this.g = graph(data);
    this.svg.append(this.world);
    this.tip.className = 'tip';
    this.root.replaceChildren(this.svg, this.side(), this.tools(), this.tip);
    this.draw();
    this.listen();
  }

  get open(): boolean {
    return this.root.classList.contains('show');
  }

  show(open: boolean): void {
    this.root.classList.toggle('show', open);
    this.hover = this.picked = null;
    if (open) this.refresh();
    else this.search.blur();
  }

  setProgress(p: ProgressView): void {
    this.progress = p;
    this.taken = new Set(p.talents);
    this.mods = sumMods(this.g, this.taken);
    if (this.open) this.refresh();
  }

  // ---------- the column on the left ----------

  private side(): HTMLElement {
    const side = document.createElement('div');
    side.className = 'side';
    this.head.className = 'head';
    this.search.type = 'search';
    this.search.placeholder = 'Chercher : esquive, cuisine…';
    this.search.setAttribute('aria-label', 'Chercher un talent');
    this.search.addEventListener('input', () => this.refresh());
    // What is typed here must not reach the game's keys.
    for (const ev of ['keydown', 'keyup', 'keypress'] as const) {
      this.search.addEventListener(ev, (e) => {
        e.stopPropagation();
        if (ev === 'keydown' && e.key === 'Escape') {
          this.search.value = '';
          this.search.blur();
          this.refresh();
        }
      });
    }
    this.found.className = 'found';
    this.branches.className = 'branches';
    this.bonus.className = 'bonus';
    for (const [id, r] of Object.entries(REGIONS)) {
      const b = document.createElement('button');
      b.type = 'button';
      b.className = id;
      b.dataset.region = id;
      b.title = `Aller à la branche ${r.nom}`;
      b.addEventListener('click', () => this.lookAt(toward(id, 480), 1.15));
      this.branches.append(b);
    }
    side.append(this.head, this.search, this.found, this.branches, this.bonus);
    return side;
  }

  private tools(): HTMLElement {
    const tools = document.createElement('div');
    tools.className = 'tools';
    for (const [label, title, fn] of [
      ['+', 'Zoomer', () => this.zoomBy(1.25)],
      ['−', 'Dézoomer', () => this.zoomBy(0.8)],
      ['⌂', 'Revenir au cœur', () => this.lookAt({ x: 0, y: 0 }, 1)],
      ['⛶', "Voir tout l'arbre", () => this.lookAtAll()],
      ['×', 'Fermer (T ou Échap)', () => this.onClose()],
    ] as const) {
      const b = document.createElement('button');
      b.type = 'button';
      b.textContent = label;
      b.title = title;
      b.setAttribute('aria-label', title);
      b.addEventListener('click', fn);
      tools.append(b);
    }
    return tools;
  }

  private refreshSide(): void {
    const p = this.progress;
    const s = p.points > 1 ? 's' : '';
    this.head.innerHTML =
      `<div class="title">Constellation des Racines</div>` +
      `<div>Niveau ${p.level} · <span class="${p.points > 0 ? 'points' : ''}">${p.points} point${s} à placer</span></div>`;
    for (const b of this.branches.children as HTMLCollectionOf<HTMLElement>) {
      const id = b.dataset.region!;
      const all = [...this.g.nodes.values()].filter((n) => n.region === id);
      const got = all.filter((n) => this.taken.has(n.id)).length;
      b.innerHTML = `<b>${REGIONS[id].nom}</b> <span>${REGIONS[id].theme}</span><i>${got}/${all.length}</i>`;
    }
    const mods = Object.entries(this.mods).sort(([a], [b]) => Number(isKeystoneMod(b)) - Number(isKeystoneMod(a)));
    this.bonus.innerHTML =
      `<div class="title">Mes bonus</div>` +
      (mods.length
        ? `<ul>${mods.map(([k, v]) => `<li${isKeystoneMod(k) ? ' class="key"' : ''}>${modLabel(k, v)}</li>`).join('')}</ul>`
        : `<p>Aucun talent pour l’instant. Chaque niveau donne un point à placer, en partant du cœur.</p>`);
  }

  // ---------- drawing ----------

  /** Draws the graph once; refresh only changes classes. */
  private draw(): void {
    const defs = el('defs', {});
    this.world.append(defs);
    for (const [id, r] of Object.entries(REGIONS)) {
      const glow = el('radialGradient', { id: `lueur-${id}` });
      glow.append(el('stop', { offset: 0, class: `lueur ${id}` }), el('stop', { offset: 1, class: `lueur ${id}`, 'stop-opacity': 0 }));
      defs.append(glow);
      const c = toward(id, 500);
      this.world.append(el('circle', { cx: c.x, cy: c.y, r: 270, fill: `url(#lueur-${id})`, class: 'halo' }));
      const at = toward(id, r.angle % 90 ? (r.angle === 45 || r.angle === 135 ? 845 : 795) : r.angle % 180 ? 725 : 790);
      const t = el('text', { x: at.x, y: at.y, class: `region ${id}` });
      t.textContent = r.nom;
      this.world.append(t);
    }
    for (const [a, list] of this.g.adj) {
      for (const b of list) {
        if (a > b) continue;
        const na = this.g.nodes.get(a)!;
        const nb = this.g.nodes.get(b)!;
        const line = el('line', { x1: na.x, y1: na.y, x2: nb.x, y2: nb.y });
        this.linkEls.push({ a, b, line });
        this.world.append(line);
      }
    }
    for (const n of this.g.nodes.values()) {
      const node = el('g', { transform: `translate(${n.x} ${n.y})` });
      node.dataset.id = n.id;
      const size = ICON[n.type];
      node.append(
        el('circle', { r: RADIUS[n.type] + 6, class: 'touch' }), // easier to aim at
        outline(n),
        el('image', { href: iconUrl(nodeIcon(n)), x: -size / 2, y: -size / 2, width: size, height: size }),
      );
      this.nodeEls.set(n.id, node);
      this.world.append(node);
    }
    // Names of the notable nodes and keystones, over everything else.
    for (const n of this.g.nodes.values()) {
      if (n.type !== 'notable' && n.type !== 'angulaire') continue;
      const t = el('text', { x: n.x, y: n.y + RADIUS[n.type] + (n.type === 'angulaire' ? 19 : 12), class: `label ${n.type}` });
      t.textContent = n.nom;
      this.world.append(t);
    }
    this.applyView();
  }

  private isTaken(id: string): boolean {
    return id === this.g.heart || this.taken.has(id);
  }

  /** The way to the node being looked at. */
  private way(): string[] {
    const id = this.hover ?? this.picked;
    return id ? pathTo(this.g, this.taken, id) : [];
  }

  private refresh(): void {
    this.refreshSide();
    this.refreshGraph();
  }

  private refreshGraph(): void {
    const points = this.progress.points;
    const way = this.way();
    const onWay = new Set(way);
    const query = this.search.value.trim();
    let hits = 0;
    for (const [id, node] of this.nodeEls) {
      const n = this.g.nodes.get(id)!;
      const near = (this.g.adj.get(id) ?? []).some((m) => this.isTaken(m));
      const state = this.isTaken(id) ? 'taken' : near ? (points > 0 ? 'can' : 'next') : 'far';
      const hit = query !== '' && matches(n, query);
      if (hit) hits++;
      node.setAttribute(
        'class',
        `node ${n.type} ${n.region} ${state}${onWay.has(id) ? ' way' : ''}${hit ? ' hit' : ''}${id === this.picked ? ' picked' : ''}`,
      );
    }
    for (const { a, b, line } of this.linkEls) {
      const lit = this.isTaken(a) && this.isTaken(b);
      // A step of the way joins two of its nodes in a row, or its first one to a taken node.
      const i = way.indexOf(a);
      const j = way.indexOf(b);
      const step = i >= 0 && j >= 0 ? Math.abs(i - j) === 1 : (i === 0 && this.isTaken(b)) || (j === 0 && this.isTaken(a));
      line.setAttribute('class', `link${lit ? ' lit' : step ? ' way' : this.isTaken(a) || this.isTaken(b) ? ' open' : ''}`);
    }
    this.svg.classList.toggle('searching', query !== '');
    this.found.textContent = query === '' ? '' : hits === 0 ? 'Aucun talent trouvé' : `${hits} talent${hits > 1 ? 's' : ''} trouvé${hits > 1 ? 's' : ''}`;
    this.refreshTip(way);
  }

  // ---------- the description ----------

  private refreshTip(way: string[]): void {
    const id = this.hover ?? this.picked;
    const n = id ? this.g.nodes.get(id) : undefined;
    this.tip.classList.toggle('show', !!n);
    if (!n || !id) return;
    const mods = Object.entries(n.mods)
      .filter(([k]) => !isKeystoneMod(k))
      .map(([k, v]) => `<li>${modLabel(k, v)}</li>`)
      .join('');
    const points = this.progress.points;
    const region = REGIONS[n.region]?.nom;
    let status = '';
    if (n.type === 'coeur') status = 'Toujours acquis.';
    else if (this.taken.has(id))
      status = canRefund(this.g, this.taken, id)
        ? 'Acquis. Clic droit pour le retirer (1 graine d’oubli).'
        : 'Acquis. D’autres nœuds en dépendent.';
    else if (way.length === 1) status = points > 0 ? 'Clic pour le prendre.' : 'À portée : il faut un point de talent (un niveau de plus).';
    else if (points >= way.length) status = this.picked === id ? '' : `À ${way.length} points d’ici. Clic pour choisir ce chemin.`;
    else status = `À ${way.length} points d’ici, tu en as ${points}.`;
    this.tip.innerHTML =
      `<div class="name">${n.nom}</div><div class="type ${n.region}">${TYPE_LABEL[n.type]}${region ? ` · ${region}` : ''}</div>` +
      (mods ? `<ul>${mods}</ul>` : '') +
      (n.description ? `<p>${n.description}</p>` : '') +
      (status ? `<div class="status">${status}</div>` : '');
    if (this.picked === id && way.length > 1 && points >= way.length) {
      const b = document.createElement('button');
      b.type = 'button';
      b.textContent = `Prendre les ${way.length} talents du chemin`;
      b.addEventListener('click', () => {
        this.picked = null;
        this.onTake(way);
      });
      this.tip.append(b);
    }
  }

  // ---------- pan and zoom ----------

  private applyView(): void {
    this.world.setAttribute('transform', `translate(${this.pan.x} ${this.pan.y}) scale(${this.zoom})`);
    this.svg.classList.toggle('loin', this.zoom < FAR);
    this.svg.classList.toggle('pres', this.zoom > NEAR);
  }

  /** Centres the view on a point of the graph. */
  private lookAt(at: { x: number; y: number }, zoom: number): void {
    this.zoom = zoom;
    this.pan = { x: -at.x * zoom, y: -at.y * zoom };
    this.applyView();
  }

  /** Shows the whole tree, clear of the top of the screen and, when there is room, of the column on the left. */
  private lookAtAll(): void {
    this.lookAt({ x: this.svg.clientWidth > 900 ? -110 : 0, y: -45 }, WHOLE);
  }

  /** Zoom by factor around a point in viewBox units (the centre by default). */
  private zoomBy(factor: number, at = { x: 0, y: 0 }): void {
    const z = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, this.zoom * factor));
    const k = z / this.zoom;
    this.pan = { x: at.x - (at.x - this.pan.x) * k, y: at.y - (at.y - this.pan.y) * k };
    this.zoom = z;
    this.applyView();
  }

  /** A screen point in viewBox units. */
  private toView(clientX: number, clientY: number): { x: number; y: number } {
    const box = this.svg.getBoundingClientRect();
    const size = Math.min(box.width, box.height);
    return {
      x: ((clientX - box.left - box.width / 2) / size) * VIEW,
      y: ((clientY - box.top - box.height / 2) / size) * VIEW,
    };
  }

  private nodeAt(ev: Event): string | undefined {
    return (ev.target as Element).closest<SVGGElement>('g.node')?.dataset.id;
  }

  private listen(): void {
    this.svg.addEventListener(
      'wheel',
      (ev) => {
        ev.preventDefault();
        this.zoomBy(ev.deltaY < 0 ? 1.15 : 1 / 1.15, this.toView(ev.clientX, ev.clientY));
      },
      { passive: false },
    );
    this.svg.addEventListener('pointerdown', (ev) => {
      if (ev.button !== 0) return;
      this.search.blur();
      this.drag = { x: ev.clientX, y: ev.clientY, px: this.pan.x, py: this.pan.y, moved: false };
    });
    window.addEventListener('pointermove', (ev) => {
      if (this.drag) {
        const a = this.toView(this.drag.x, this.drag.y);
        const b = this.toView(ev.clientX, ev.clientY);
        if (Math.abs(ev.clientX - this.drag.x) + Math.abs(ev.clientY - this.drag.y) > 4) this.drag.moved = true;
        this.pan = { x: this.drag.px + b.x - a.x, y: this.drag.py + b.y - a.y };
        this.applyView();
      }
    });
    window.addEventListener('pointerup', () => {
      setTimeout(() => (this.drag = null));
    });
    this.svg.addEventListener('click', (ev) => {
      if (this.drag?.moved) return;
      const id = this.nodeAt(ev);
      if (id && ev.shiftKey) this.refund(id);
      else if (id) this.pick(id);
      else {
        this.picked = null;
        this.refreshGraph();
      }
    });
    this.svg.addEventListener('contextmenu', (ev) => {
      ev.preventDefault();
      const id = this.nodeAt(ev);
      if (id) this.refund(id);
    });
    this.svg.addEventListener('pointerover', (ev) => {
      if (ev.pointerType === 'touch') return; // a tap picks; there is no hovering
      const id = this.nodeAt(ev) ?? null;
      if (id === this.hover || this.drag?.moved) return;
      this.hover = id;
      this.refreshGraph();
    });
    this.svg.addEventListener('pointerleave', () => {
      if (!this.hover) return;
      this.hover = null;
      this.refreshGraph();
    });
  }

  /** A click on a node: takes it when it is the next step, else shows the way to it. */
  private pick(id: string): void {
    const way = pathTo(this.g, this.taken, id);
    if (way.length === 1 && this.progress.points > 0) {
      this.picked = null;
      this.onTake(way);
      return;
    }
    this.picked = id;
    this.refreshGraph();
  }

  private refund(id: string): void {
    if (canRefund(this.g, this.taken, id)) this.onRefund(id);
  }
}
