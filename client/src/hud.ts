import { formatTime } from './clock';
import { BagPanel } from './bagPanel';
import { Guide, type GuideStep } from './guide';
import { esc, headHtml, needHtml, stored } from './html';
import { buildingHtml, iconHtml, iconUrl } from './icons';
import { BAR_SLOTS, QuickBar } from './quickbar';
import type { Tone } from './target';
import { cardTitle, type TamingCard } from './taming';
import { buildHotbar, buildState, itemLabel, usableItems, type Content, type HotbarSlot } from './content';
import type { ConnectionState } from './net/Connection';
import type { CardView, ClockView, ProgressView, StatsView, TurnView } from './net/protocol';
import { levelProgress } from './talents';

const ITEM_ORDER = [
  'bois', 'pierre', 'fibre', 'navet', 'ble', 'feve', 'carotte', 'pomme-de-terre', 'tomate', 'fraise', 'citrouille',
  'baies', 'champignon', 'fleur-des-pres',
  'navet-lune', 'ble-ambre', 'feve-ronce', 'ration',
  'lait-de-chevre', 'dent-de-rongeur', 'plume-noire', 'epine', 'eclat-de-carapace',
];

/** What the build menu offers besides buildings. */
export const DISMANTLE = 'demonter';

const BAR_KEY = 'lostvalley.barre';
const GUIDE_KEY = 'lostvalley.guide';

/** What the player asks for by pressing something on the overlay. */
export interface HudActions {
  pick(index: number): void;
  pickBuilding(kind: string): void;
  chest(op: 'deposer' | 'prendre', item: string): void;
  card(slot: number, op: 'invoquer' | 'relacher'): void;
  use(): void; // the action hint was pressed: same as E
  cancel(): void; // give up what is being placed, or close a side panel
}

/** The HTML overlay: gauges, clock, hotbar, bag, chest and short messages. */
export class Hud {
  private readonly status = document.getElementById('status')!;
  private readonly clock = document.getElementById('clock')!;
  private readonly energy = document.getElementById('energy')!;
  private readonly gains = document.getElementById('gains')!;
  private readonly guideBox = document.getElementById('guide')!;
  private readonly hotbar = document.getElementById('hotbar')!;
  private readonly toast = document.getElementById('toast')!;
  private readonly turn = document.getElementById('turn')!;
  private readonly buildMenu = document.getElementById('build')!;
  private readonly chestPanel = document.getElementById('chest')!;
  private readonly level = document.getElementById('level')!;
  private readonly hint = document.getElementById('hint')!;
  private readonly fiche = document.getElementById('fiche')!;
  private readonly cardsBar = document.getElementById('cartes')!;
  private cards: CardView[] = [];
  private readonly bag: BagPanel;
  private readonly bar = new QuickBar(load(BAR_KEY));
  private readonly guide = new Guide(load(GUIDE_KEY));
  private gained = new Map<string, { n: number; el: HTMLElement; timer: number }>();
  private bagKnown = false; // past the first bag: what comes next was picked up
  private progressKnown = false;
  private heldUntil = 0; // the name of the item in hand shows for a moment after a change
  private water = { now: 0, max: 0 };
  private building = false;
  private releaseAsk = -1; // the slot whose release waits for a second right click
  private releaseTimer = 0;
  private ficheKey = '';
  private hintKey = '';
  private built = new Set<string>();
  private buildChoice = '';
  private chestItems: Record<string, number> = {};
  private items: Record<string, number> = {};
  private tools: string[] = [];
  private slots: (HotbarSlot | null)[] = [];
  private selectedItem = '';
  private toastTimer = 0;

  constructor(
    private readonly content: Content,
    private readonly on: HudActions,
  ) {
    this.bag = new BagPanel(content, rank, (item) => this.takeInHand(item));
    // Pressing a button must not steal the keyboard: Space would press it again.
    document.getElementById('hud')!.addEventListener('mousedown', (ev) => {
      if ((ev.target as HTMLElement).closest('button')) ev.preventDefault();
    });
    document.querySelector('#ouvrir-carnet .livre')!.innerHTML = iconHtml('carnet', 24);
    document.getElementById('revoir-guide')!.addEventListener('click', () => {
      this.guide.restart();
      this.renderGuide();
    });
    this.renderGuide();
    this.hint.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-do]');
      if (el?.dataset.do === 'use') this.on.use();
      if (el?.dataset.do === 'cancel') this.on.cancel();
    });
    this.fiche.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-item]');
      if (el) this.takeInHand(el.dataset.item!);
    });
    this.cardsBar.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-card]');
      if (el && this.cards[Number(el.dataset.card)]?.kind) this.on.card(Number(el.dataset.card), 'invoquer');
    });
    this.cardsBar.addEventListener('contextmenu', (ev) => {
      ev.preventDefault();
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-card]');
      const slot = el ? Number(el.dataset.card) : -1;
      if (slot < 0 || !this.cards[slot]?.kind) return;
      if (this.releaseAsk === slot) {
        this.releaseAsk = -1;
        this.on.card(slot, 'relacher');
      } else {
        this.releaseAsk = slot;
        window.clearTimeout(this.releaseTimer);
        this.releaseTimer = window.setTimeout(() => {
          this.releaseAsk = -1;
          this.renderCards();
        }, 3000);
        this.say('Clic droit encore une fois pour la relâcher pour de bon.');
      }
      this.renderCards();
    });
    this.hotbar.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-slot]');
      if (el) this.on.pick(Number(el.dataset.slot));
    });
    this.buildMenu.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-kind]');
      if (el && !el.hasAttribute('disabled')) this.on.pickBuilding(el.dataset.kind!);
    });
    this.chestPanel.addEventListener('click', (ev) => {
      const target = ev.target as HTMLElement;
      if (target.closest('[data-close]')) return this.on.cancel();
      if (target.closest('[data-ranger]')) return this.putAway().forEach((item) => this.on.chest('deposer', item));
      const el = target.closest<HTMLElement>('[data-op]');
      if (el) this.on.chest(el.dataset.op as 'deposer' | 'prendre', el.dataset.item!);
    });
  }

  setConnection(state: ConnectionState, players = 0): void {
    this.status.classList.toggle('online', state === 'online');
    // Alone and online: nothing to say.
    this.status.classList.toggle('show', state !== 'online' || players > 1);
    const text =
      state === 'online'
        ? `${players} ${players > 1 ? 'âmes' : 'âme'} dans la vallée`
        : state === 'connecting'
          ? 'Connexion…'
          : 'Hors ligne, nouvelle tentative…';
    if (this.status.textContent !== text) this.status.textContent = text;
    this.status.title = state === 'online' ? 'En ligne' : text;
  }

  setClock(view: ClockView, minute: number): void {
    const hour = Math.floor(minute / 60) % 24;
    const night = hour >= 20 || hour < 6;
    const sky = view.weather === 'pluie' ? 'pluie' : night ? 'lune' : 'soleil';
    const label = view.weather === 'pluie' ? 'Pluie' : night ? 'Nuit claire' : 'Soleil';
    const key = `${view.season}|${view.seasonDay}|${formatTime(minute)}|${sky}`;
    if (this.clock.dataset.key === key) return;
    this.clock.dataset.key = key;
    this.clock.innerHTML =
      `<img class="sky" alt="${label}" title="${label}" src="${iconUrl(sky)}">` +
      `<span class="time">${formatTime(minute)}</span>` +
      `<span class="date">${view.season} ${view.seasonDay}</span>`;
  }

  setStats(s: StatsView): void {
    const pct = Math.round((100 * s.energy) / Math.max(1, s.maxEnergy));
    const hp = Math.round((100 * s.hp) / Math.max(1, s.maxHp));
    // One heart per point of life while it fits; a gauge beyond that.
    const hearts =
      s.maxHp <= 14
        ? Array.from({ length: s.maxHp }, (_, i) => `<img alt="" src="${iconUrl(i < s.hp ? 'coeur' : 'coeur-vide')}">`).join('')
        : `<span class="bar hp"><span style="width:${hp}%"></span></span>`;
    const low = pct <= 15;
    this.energy.innerHTML =
      `<div class="hearts" title="Vie ${s.hp}/${s.maxHp}">${hearts}</div>` +
      `<div class="row" title="Énergie ${s.energy}/${s.maxEnergy}"><img alt="Énergie" src="${iconUrl('eclair')}">` +
      `<span class="bar"><span style="width:${pct}%"></span></span>` +
      (low ? `<span class="num">${s.energy}</span>` : '') +
      (s.meal
        ? `<span class="meal" title="${esc(`${itemLabel(s.meal, this.content)} : ${this.content.cuisine?.[s.meal]?.description ?? ''} Jusqu'au matin.`)}">${iconHtml(s.meal, 20)}</span>`
        : '') +
      `</div>`;
    if (this.water.now !== s.water || this.water.max !== s.waterMax) {
      this.water = { now: s.water, max: s.waterMax };
      this.renderHotbar();
    }
    this.energy.classList.toggle('low', low);
    this.energy.classList.toggle('hurt', hp <= 30);
  }

  /** Level, experience and talent points waiting to be spent. */
  setProgress(p: ProgressView): void {
    const pct = Math.round(100 * levelProgress(p.xp, p.levelXp, p.nextXp));
    this.level.innerHTML =
      `<span class="badge">${p.level}</span><span class="bar xp"><span style="width:${pct}%"></span></span>`;
    this.level.title = `Niveau ${p.level} · ${p.xp - p.levelXp}/${p.nextXp - p.levelXp} XP`;
    // A returning player is no beginner; asking for the tips again still shows them.
    if (p.level > 1 && !this.progressKnown) {
      this.guide.finish();
      this.renderGuide();
    }
    this.progressKnown = true;
  }

  // ---------- first steps ----------

  /** The player did something the first-steps tips teach. */
  did(step: GuideStep): void {
    if (this.guide.did(step)) this.renderGuide();
  }

  private renderGuide(): void {
    this.guideBox.innerHTML = this.guide.tip(window.matchMedia('(pointer: coarse)').matches);
    save(GUIDE_KEY, this.guide.done);
  }

  /** Bigger windows zoom the game in; the overlay follows, in quarter steps. */
  setScale(gameZoom: number): void {
    const scale = Math.min(2, Math.max(1, Math.floor((gameZoom / 3) * 4) / 4));
    document.getElementById('hud')!.style.setProperty('zoom', String(scale));
  }

  /** The combat indicator: hidden outside combat. */
  setTurn(t: TurnView): void {
    this.turn.classList.toggle('show', t.engaged);
    this.turn.classList.toggle('ready', t.engaged && t.ready);
    this.turn.textContent = !t.engaged
      ? ''
      : t.ready
        ? 'À toi de jouer · X : attendre'
        : 'Les bêtes bougent…';
  }

  // ---------- build menu ----------

  get buildOpen(): boolean {
    return this.building;
  }

  /** The kinds the menu offers, in order: what keys 1–9 pick while it is open. */
  get buildKinds(): string[] {
    return [...Object.keys(this.content.batiments), DISMANTLE];
  }

  setBuilt(kinds: Set<string>): void {
    this.built = kinds;
    if (this.buildOpen) this.renderBuild();
  }

  showBuild(open: boolean, choice = this.buildChoice): void {
    this.buildChoice = choice;
    this.building = open;
    if (open) this.renderBuild();
  }

  private renderBuild(): void {
    const rows = this.buildKinds.map((kind, i) => {
      const el = document.createElement('button');
      el.type = 'button';
      el.className = 'entry';
      el.dataset.kind = kind;
      if (kind === this.buildChoice) el.classList.add('selected');
      const key = `<span class="key">${i < 9 ? i + 1 : ''}</span>`;
      if (kind === DISMANTLE) {
        el.innerHTML = `${key}<span class="pic">${iconHtml('pioche', 28)}</span><b>Démonter</b><span class="why">Rend tout le matériel.</span>`;
        return el;
      }
      const def = this.content.batiments[kind];
      const state = buildState(def, this.items, this.built);
      el.classList.add(state);
      const locked = state === 'locked';
      if (locked) el.setAttribute('disabled', '');
      const needs = Object.entries(def.cout)
        .map(([item, n]) => needHtml(iconHtml(item, 18), itemLabel(item, this.content), this.items[item] ?? 0, n))
        .join('');
      // The description only shows for the plan in hand: the list stays short.
      el.title = def.description ?? '';
      el.innerHTML =
        `${key}<span class="pic">${buildingHtml(kind, def.largeur, 32)}</span><b>${esc(def.nom)}</b>` +
        (locked
          ? `<span class="why">Il faut d’abord : ${esc(this.content.batiments[def.requiert ?? '']?.nom ?? '')}</span>`
          : `<span class="needs">${needs}</span>`) +
        (kind === this.buildChoice ? `<span class="why">${esc(def.description ?? '')}</span>` : '');
      return el;
    });
    this.buildMenu.replaceChildren(...rows);
  }

  // ---------- house chest ----------

  get chestOpen(): boolean {
    return this.chestPanel.classList.contains('show');
  }

  showChest(open: boolean, items?: Record<string, number>): void {
    if (items) this.chestItems = items;
    this.chestPanel.classList.toggle('show', open);
    if (open) this.renderChest();
  }

  private renderChest(): void {
    const column = (title: string, items: Record<string, number>, op: 'deposer' | 'prendre') => {
      const col = document.createElement('div');
      col.className = 'col';
      const h = document.createElement('div');
      h.className = 'title';
      h.textContent = title;
      col.append(h);
      const keys = stored(items).sort((a, b) => rank(a) - rank(b));
      if (keys.length === 0) {
        const empty = document.createElement('div');
        empty.className = 'empty';
        empty.textContent = 'Vide';
        col.append(empty);
      }
      for (const k of keys) {
        const b = document.createElement('button');
        b.type = 'button';
        b.dataset.op = op;
        b.dataset.item = k;
        b.innerHTML = `${iconHtml(k, 20)}<span class="name">${esc(itemLabel(k, this.content))}</span> <span class="count">${items[k]}</span>`;
        col.append(b);
      }
      return col;
    };
    this.chestPanel.innerHTML =
      headHtml('Coffre') +
      `<button type="button" class="entry ranger" data-ranger${this.putAway().length ? '' : ' disabled'}>Tout ranger <small>sauf graines et plats</small></button>`;
    this.chestPanel.append(column('Dans le sac', this.items, 'deposer'), column('À l’abri', this.chestItems, 'prendre'));
  }

  /** What "Tout ranger" puts in the chest: all but what one farms and eats with. */
  private putAway(): string[] {
    return stored(this.items).filter((k) => !k.startsWith('graine-') && !this.content.cuisine?.[k]);
  }

  /** A fresh start: the tools carried. The bag follows, with setInventory. */
  setTools(tools: string[]): void {
    this.tools = tools;
    this.bagKnown = false;
  }

  setInventory(items: Record<string, number>): void {
    if (this.bagKnown && !this.chestOpen) {
      for (const k of stored(items)) {
        const n = items[k] - (this.items[k] ?? 0);
        if (n > 0) this.showGain(k, n);
      }
    }
    this.bagKnown = true;
    this.items = { ...items };
    this.bag.setBag(this.items);
    this.bar.update(usableItems(this.items, this.content).map((s) => s.item), BAR_SLOTS - this.tools.length);
    save(BAR_KEY, this.bar.items);
    this.renderHotbar();
    if (this.buildOpen) this.renderBuild();
    if (this.chestOpen) this.renderChest();
  }

  /** "+3 Bois", for a moment. Picking up more of it adds to the same line. */
  private showGain(item: string, n: number): void {
    let g = this.gained.get(item);
    if (!g) {
      g = { n: 0, el: document.createElement('div'), timer: 0 };
      this.gained.set(item, g);
      this.gains.append(g.el);
    }
    g.n += n;
    g.el.innerHTML = `${iconHtml(item, 20)}+${g.n} ${esc(itemLabel(item, this.content))}`;
    window.clearTimeout(g.timer);
    g.timer = window.setTimeout(() => {
      this.gained.get(item)?.el.remove();
      this.gained.delete(item);
    }, 2400);
  }

  showBag(open: boolean): void {
    this.bag.show(open);
  }

  /** The slots of the hotbar, for the scene to pick from; empty ones are null. */
  get hotbarSlots(): (HotbarSlot | null)[] {
    return this.slots;
  }

  /** Takes an item of the bag in hand, giving it a slot of the bar if it has none. */
  private takeInHand(item: string): void {
    const i = this.bar.put(item);
    if (i < 0) return;
    save(BAR_KEY, this.bar.items);
    this.renderHotbar();
    this.on.pick(this.tools.length + i);
  }

  select(item: string): void {
    if (item !== this.selectedItem) this.heldUntil = Date.now() + 1600;
    this.selectedItem = item;
    this.bar.touch(item);
    this.bag.select(item);
    this.renderHotbar();
  }

  /** What E will do on the faced tile, shown above the hotbar. Pressing it does it. */
  setHint(verb: string, tone: Tone, cancellable = false): void {
    const held = Date.now() < this.heldUntil ? (this.slots.find((s) => s?.item === this.selectedItem)?.label ?? '') : '';
    const key = `${verb}|${tone}|${held}|${cancellable}`;
    if (key === this.hintKey) return;
    this.hintKey = key;
    this.hint.className = `tone-${tone}`;
    this.hint.innerHTML =
      (held ? `<span class="held">${esc(held)}</span>` : '') +
      (!verb
        ? ''
        : tone === 'blocked'
          ? `<span class="act">${esc(verb)}</span>`
          : `<button type="button" class="act" data-do="use"><kbd>E</kbd> ${esc(verb)}</button>`) +
      (cancellable ? `<button type="button" class="annuler" data-do="cancel"><kbd>Échap</kbd> Annuler</button>` : '');
  }

  /** The taming card of the creature close by, or none: a line from afar, everything when facing it. */
  setTamingCard(card: TamingCard | null, faced = false): void {
    const key = card ? `${faced}${JSON.stringify(card)}` : '';
    if (key === this.ficheKey) return;
    this.ficheKey = key;
    this.fiche.classList.toggle('show', !!card);
    if (!card) {
      this.fiche.innerHTML = '';
      return;
    }
    if (!faced) {
      this.fiche.innerHTML = `<div class="head"><b>${esc(card.name)}</b><span class="role">${esc(card.role)}</span></div><div class="next">${esc(card.hint)}</div>`;
      return;
    }
    const mark = { done: '✔', now: '➜', todo: '·', missing: '✘' } as const;
    const steps = card.steps
      .map((s, i) => `<li class="${s.state}"><span class="mark">${mark[s.state]}</span><span>${i + 1}. ${esc(s.text)}</span></li>`)
      .join('');
    const diet = card.diet
      .map(
        (d) =>
          `<button type="button"${d.have ? ` data-item="${esc(d.item)}"` : ' disabled'} class="food${d.have ? '' : ' none'}${d.inHand ? ' hand' : ''}${d.wanted ? ' wanted' : ''}" title="${esc(d.label)}">` +
          `${iconHtml(d.item, 18)}<span class="n">${d.have}</span></button>`,
      )
      .join('');
    this.fiche.innerHTML =
      `<div class="head"><b>${esc(card.name)}</b><span class="role">${esc(card.role)}</span></div>` +
      `<div class="what">${esc(card.roleText)}</div>` +
      (card.mimic ? `<div class="mimic"><span class="label">Imite</span> ${esc(card.mimic)}</div>` : '') +
      `<div class="status">${esc(card.status)} <span class="mood">${esc(card.mood)}</span></div>` +
      (steps ? `<ol>${steps}</ol>` : '') +
      `<div class="diet"><span class="label">Elle mange</span>${diet}</div>` +
      `<div class="next">${esc(card.hint)}</div>`;
  }

  // ---------- creature cards ----------

  /** The player's creature cards, left of the hotbar. Empty ones do not show. */
  setCards(cards: CardView[]): void {
    this.cards = cards;
    this.renderCards();
  }

  private renderCards(): void {
    this.cardsBar.replaceChildren(
      ...this.cards.flatMap((c, i) => {
        if (!c.kind) return [];
        const el = document.createElement('button');
        el.type = 'button';
        el.className = 'carte';
        el.dataset.card = String(i);
        el.title = cardTitle(c, i, this.content);
        if (c.out === 'suit') el.classList.add('dehors');
        if (c.out === 'maison') el.classList.add('abri');
        if (c.resting) el.classList.add('epuisee');
        if (this.releaseAsk === i) el.classList.add('relacher');
        const hp = c.maxHp ? Math.round((100 * (c.hp ?? 0)) / c.maxHp) : 0;
        el.innerHTML =
          `<span class="key">⇧${i + 1}</span>` +
          `${iconHtml(c.kind, 32)}<span class="pv"><span style="width:${hp}%"></span></span>` +
          (c.out === 'maison' ? '<span class="etat">abri</span>' : c.resting ? '<span class="etat">zZ</span>' : '');
        return el;
      }),
    );
  }

  say(text: string, ms = 2600): void {
    this.toast.textContent = text;
    this.toast.classList.add('show');
    window.clearTimeout(this.toastTimer);
    this.toastTimer = window.setTimeout(() => this.toast.classList.remove('show'), ms);
  }

  private renderHotbar(): void {
    const usable = new Map(usableItems(this.items, this.content).map((s) => [s.item, s]));
    this.slots = [...buildHotbar(this.tools, {}, this.content), ...this.bar.items.map((i) => usable.get(i ?? '') ?? null)];
    this.hotbar.replaceChildren(
      ...this.slots.map((s, i) => {
        if (!s) {
          const empty = document.createElement('span');
          empty.className = 'slot vide';
          return empty;
        }
        const el = document.createElement('button');
        el.type = 'button';
        el.className = `slot ${s.kind}`;
        el.dataset.slot = String(i);
        if (s.item === this.selectedItem) el.classList.add('selected');
        el.title = s.label;
        const key = document.createElement('span');
        key.className = 'key';
        key.textContent = String(i + 1);
        const icon = iconHtml(s.item, 32);
        el.innerHTML = icon || `<span class="name">${esc(s.label)}</span>`;
        el.prepend(key);
        if (s.count !== undefined) {
          const c = document.createElement('span');
          c.className = 'count';
          c.textContent = String(s.count);
          el.append(c);
        }
        if (s.item === 'arrosoir' && this.water.max) {
          el.title = `${s.label} : ${this.water.now}/${this.water.max}`;
          const gauge = document.createElement('span');
          gauge.className = this.water.now ? 'eau' : 'eau vide';
          gauge.innerHTML = `<span style="width:${Math.round((100 * this.water.now) / this.water.max)}%"></span>`;
          el.append(gauge);
        }
        return el;
      }),
    );
  }
}

/** Small lists kept in the browser: the bar's order, the tips already seen. */
function load(key: string): string[] {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(key) ?? '[]');
    return Array.isArray(saved) ? saved : [];
  } catch {
    return [];
  }
}

function save(key: string, value: readonly (string | null)[]): void {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // Private windows may refuse: the list is then only kept for this visit.
  }
}

function rank(item: string): number {
  const i = ITEM_ORDER.indexOf(item);
  return i === -1 ? ITEM_ORDER.length : i;
}
