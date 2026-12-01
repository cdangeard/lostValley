import { formatTime } from './clock';
import { iconHtml, iconUrl } from './icons';
import type { Tone } from './target';
import { cardTitle, type TamingCard } from './taming';
import { buildHotbar, buildState, costLabel, itemLabel, type Content, type HotbarSlot } from './content';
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

/** The HTML overlay: status, clock, energy, hotbar, bag and short messages. */
export class Hud {
  private readonly status = document.getElementById('status')!;
  private readonly clock = document.getElementById('clock')!;
  private readonly energy = document.getElementById('energy')!;
  private readonly inventory = document.getElementById('inventory')!;
  private readonly hotbar = document.getElementById('hotbar')!;
  private readonly toast = document.getElementById('toast')!;
  private readonly turn = document.getElementById('turn')!;
  private readonly buildMenu = document.getElementById('build')!;
  private readonly chestPanel = document.getElementById('chest')!;
  private readonly level = document.getElementById('level')!;
  private readonly hint = document.getElementById('hint')!;
  private readonly keysPanel = document.getElementById('keys')!;
  private readonly fiche = document.getElementById('fiche')!;
  private readonly cardsBar = document.getElementById('cartes')!;
  private cards: CardView[] = [];
  private releaseAsk = -1; // the slot whose release waits for a second right click
  private releaseTimer = 0;
  private ficheKey = '';
  private hintKey = '';
  private built = new Set<string>();
  private buildChoice = '';
  private chestItems: Record<string, number> = {};
  private items: Record<string, number> = {};
  private tools: string[] = [];
  private slots: HotbarSlot[] = [];
  private selectedItem = '';
  private toastTimer = 0;

  constructor(
    private readonly content: Content,
    private readonly onPick: (index: number) => void,
    private readonly onBuildPick: (kind: string) => void,
    private readonly onChest: (op: 'deposer' | 'prendre', item: string) => void,
    private readonly onCard: (slot: number, op: 'invoquer' | 'relacher') => void = () => {},
  ) {
    this.cardsBar.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-card]');
      if (el && this.cards[Number(el.dataset.card)]?.kind) this.onCard(Number(el.dataset.card), 'invoquer');
    });
    this.cardsBar.addEventListener('contextmenu', (ev) => {
      ev.preventDefault();
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-card]');
      const slot = el ? Number(el.dataset.card) : -1;
      if (slot < 0 || !this.cards[slot]?.kind) return;
      if (this.releaseAsk === slot) {
        this.releaseAsk = -1;
        this.onCard(slot, 'relacher');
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
      if (el) this.onPick(Number(el.dataset.slot));
    });
    this.buildMenu.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-kind]');
      if (el && !el.hasAttribute('disabled')) this.onBuildPick(el.dataset.kind!);
    });
    this.chestPanel.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-op]');
      if (el) this.onChest(el.dataset.op as 'deposer' | 'prendre', el.dataset.item!);
    });
  }

  setConnection(state: ConnectionState, players = 0): void {
    this.status.classList.toggle('online', state === 'online');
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
      `<span class="date">${view.season} · jour ${view.seasonDay}</span>`;
  }

  setStats(s: StatsView): void {
    const pct = Math.round((100 * s.energy) / Math.max(1, s.maxEnergy));
    const hp = Math.round((100 * s.hp) / Math.max(1, s.maxHp));
    // One heart per point of life while it fits; a gauge beyond that.
    const hearts =
      s.maxHp <= 14
        ? Array.from({ length: s.maxHp }, (_, i) => `<img alt="" src="${iconUrl(i < s.hp ? 'coeur' : 'coeur-vide')}">`).join('')
        : `<span class="bar hp"><span style="width:${hp}%"></span></span>`;
    this.energy.innerHTML =
      `<div class="hearts" title="Vie ${s.hp}/${s.maxHp}">${hearts}</div>` +
      `<div class="row" title="Énergie ${s.energy}/${s.maxEnergy}"><span class="label">Énergie</span>` +
      `<span class="bar"><span style="width:${pct}%"></span></span></div>` +
      `<div class="row water" title="Arrosoir"><img alt="" src="${iconUrl('goutte')}"><span class="num">${s.water}/${s.waterMax}</span>` +
      (s.meal
        ? `<span class="meal" title="${esc(`${itemLabel(s.meal, this.content)} : ${this.content.cuisine?.[s.meal]?.description ?? ''} Jusqu'au matin.`)}">${iconHtml(s.meal, 18)}${esc(itemLabel(s.meal, this.content))}</span>`
        : '') +
      `</div>`;
    this.energy.classList.toggle('low', pct <= 15);
    this.energy.classList.toggle('hurt', hp <= 30);
  }

  /** Level, experience and talent points waiting to be spent. */
  setProgress(p: ProgressView): void {
    const pct = Math.round(100 * levelProgress(p.xp, p.levelXp, p.nextXp));
    const pts = p.points > 0 ? `<span class="points">+${p.points} · <kbd>T</kbd></span>` : '';
    this.level.innerHTML =
      `<span class="badge" title="Niveau ${p.level}">${p.level}</span><span class="bar xp" title="${p.xp - p.levelXp}/${p.nextXp - p.levelXp} XP"><span style="width:${pct}%"></span></span>${pts}`;
    this.level.classList.toggle('ready', p.points > 0);
  }

  /** The combat indicator: hidden outside combat. */
  setTurn(t: TurnView): void {
    this.turn.classList.toggle('show', t.engaged);
    this.turn.classList.toggle('ready', t.engaged && t.ready);
    this.turn.textContent = !t.engaged
      ? ''
      : t.ready
        ? 'Au pas · à toi de jouer (X : attendre)'
        : 'Au pas · les bêtes bougent…';
  }

  // ---------- build menu ----------

  get buildOpen(): boolean {
    return this.buildMenu.classList.contains('show');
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
    this.buildMenu.classList.toggle('show', open);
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
        el.innerHTML = `${key}<b>Démonter</b><span class="cost">Rend tout le matériel</span>`;
        return el;
      }
      const def = this.content.batiments[kind];
      const state = buildState(def, this.items, this.built);
      el.classList.add(state);
      const why =
        state === 'locked' ? `Il faut d'abord : ${this.content.batiments[def.requiert ?? '']?.nom ?? def.requiert}` : def.description ?? '';
      el.innerHTML =
        `${key}<b>${def.nom}</b> <span class="size">${def.largeur}×${def.hauteur}</span>` +
        `<span class="cost">${costLabel(def.cout, this.content)}</span><span class="why">${why}</span>`;
      if (state === 'locked') el.setAttribute('disabled', '');
      return el;
    });
    const title = document.createElement('div');
    title.className = 'title';
    title.textContent = 'Construire · E pour poser, B ou Échap pour fermer';
    this.buildMenu.replaceChildren(title, ...rows);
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
      const keys = Object.keys(items)
        .filter((k) => items[k] > 0)
        .sort((a, b) => rank(a) - rank(b));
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
    const note = document.createElement('div');
    note.className = 'note';
    note.textContent = 'Clique un objet pour le déplacer. Le coffre est à l’abri : si tu tombes, seul le sac est perdu.';
    this.chestPanel.replaceChildren(
      column('Sac', this.items, 'deposer'),
      column('Coffre', this.chestItems, 'prendre'),
      note,
    );
  }

  setTools(tools: string[]): void {
    this.tools = tools;
    this.renderHotbar();
  }

  setInventory(items: Record<string, number>): void {
    const before = this.items;
    this.items = { ...items };
    const keys = Object.keys(items)
      .filter((k) => items[k] > 0 && !k.startsWith('graine-'))
      .sort((a, b) => rank(a) - rank(b));
    this.inventory.replaceChildren(
      ...keys.map((k) => {
        const el = document.createElement('div');
        el.className = 'item';
        el.title = itemLabel(k, this.content);
        const icon = iconHtml(k, 24);
        el.innerHTML = icon || `<span class="name">${esc(itemLabel(k, this.content))}</span>`;
        const count = document.createElement('span');
        count.className = 'count';
        count.textContent = String(items[k]);
        if ((before[k] ?? 0) < items[k]) el.classList.add('bump');
        el.append(count);
        return el;
      }),
    );
    this.renderHotbar();
    if (this.buildOpen) this.renderBuild();
    if (this.chestOpen) this.renderChest();
  }

  /** The slots of the hotbar, for the scene to pick from. */
  get hotbarSlots(): HotbarSlot[] {
    return this.slots;
  }

  select(item: string): void {
    this.selectedItem = item;
    this.renderHotbar();
  }

  /** What E will do on the faced tile, shown above the hotbar. */
  setHint(verb: string, tone: Tone): void {
    const slot = this.slots.find((s) => s.item === this.selectedItem);
    const key = `${verb}|${tone}|${slot?.label ?? ''}`;
    if (key === this.hintKey) return;
    this.hintKey = key;
    this.hint.className = `tone-${tone}`;
    this.hint.innerHTML =
      `<span class="held">${esc(slot ? slot.label : 'Mains nues')}</span>` +
      (verb ? `<span class="act"><kbd>E</kbd> ${esc(verb)}</span>` : '');
  }

  /** The taming card of the creature close by, or none. */
  setTamingCard(card: TamingCard | null): void {
    const key = card ? JSON.stringify(card) : '';
    if (key === this.ficheKey) return;
    this.ficheKey = key;
    this.fiche.classList.toggle('show', !!card);
    if (!card) {
      this.fiche.innerHTML = '';
      return;
    }
    const mark = { done: '✔', now: '➜', todo: '·', missing: '✘' } as const;
    const steps = card.steps
      .map((s, i) => `<li class="${s.state}"><span class="mark">${mark[s.state]}</span><span>${i + 1}. ${esc(s.text)}</span></li>`)
      .join('');
    const progress = card.progress
      ? `<div class="trust" title="Étapes ${card.progress.value}/${card.progress.max}"><span class="label">Étapes</span>` +
        `<span class="bar"><span style="width:${Math.round((100 * card.progress.value) / Math.max(1, card.progress.max))}%"></span></span>` +
        `<span class="num">${card.progress.value}/${card.progress.max}</span></div>`
      : '';
    const diet = card.diet
      .map(
        (d) =>
          `<span class="food${d.have ? '' : ' none'}${d.inHand ? ' hand' : ''}${d.wanted ? ' wanted' : ''}" title="${esc(d.label)}">` +
          `${iconHtml(d.item, 18)}<span class="n">${d.have}</span></span>`,
      )
      .join('');
    this.fiche.innerHTML =
      `<div class="head"><b>${esc(card.name)}</b><span class="role">${esc(card.role)}</span></div>` +
      `<div class="what">${esc(card.roleText)}</div>` +
      (card.mimic ? `<div class="mimic"><span class="label">Imite</span> ${esc(card.mimic)}</div>` : '') +
      `<div class="status">${esc(card.status)} <span class="mood">${esc(card.mood)}</span></div>` +
      progress +
      (steps ? `<ol>${steps}</ol>` : '') +
      `<div class="diet"><span class="label">Elle mange</span>${diet}</div>` +
      `<div class="next">${esc(card.hint)}</div>`;
  }

  // ---------- creature cards ----------

  /** The player's creature cards, under the hotbar's left. */
  setCards(cards: CardView[]): void {
    this.cards = cards;
    this.renderCards();
  }

  private renderCards(): void {
    this.cardsBar.replaceChildren(
      ...this.cards.map((c, i) => {
        const el = document.createElement('button');
        el.type = 'button';
        el.className = 'carte';
        el.dataset.card = String(i);
        el.title = cardTitle(c, i, this.content);
        if (!c.kind) el.classList.add('vide');
        if (c.out === 'suit') el.classList.add('dehors');
        if (c.out === 'maison') el.classList.add('abri');
        if (c.resting) el.classList.add('epuisee');
        if (this.releaseAsk === i) el.classList.add('relacher');
        const hp = c.kind && c.maxHp ? Math.round((100 * (c.hp ?? 0)) / c.maxHp) : 0;
        el.innerHTML =
          `<span class="key">⇧${i + 1}</span>` +
          (c.kind
            ? `${iconHtml(c.kind, 32)}<span class="pv"><span style="width:${hp}%"></span></span>` +
              (c.out === 'maison' ? '<span class="etat">abri</span>' : c.resting ? '<span class="etat">zZ</span>' : '')
            : '');
        return el;
      }),
    );
  }

  toggleKeys(show = !this.keysPanel.classList.contains('show')): void {
    this.keysPanel.classList.toggle('show', show);
  }

  say(text: string, ms = 2600): void {
    this.toast.textContent = text;
    this.toast.classList.add('show');
    window.clearTimeout(this.toastTimer);
    this.toastTimer = window.setTimeout(() => this.toast.classList.remove('show'), ms);
  }

  private renderHotbar(): void {
    this.slots = buildHotbar(this.tools, this.items, this.content);
    this.hotbar.replaceChildren(
      ...this.slots.map((s, i) => {
        const el = document.createElement('button');
        el.type = 'button';
        el.className = `slot ${s.kind}`;
        el.dataset.slot = String(i);
        if (s.item === this.selectedItem) el.classList.add('selected');
        el.title = s.label;
        const key = document.createElement('span');
        key.className = 'key';
        key.textContent = i < 9 ? String(i + 1) : '';
        const icon = iconHtml(s.item, 32);
        el.innerHTML = icon || `<span class="name">${esc(s.label)}</span>`;
        el.prepend(key);
        if (s.count !== undefined) {
          const c = document.createElement('span');
          c.className = 'count';
          c.textContent = String(s.count);
          el.append(c);
        }
        return el;
      }),
    );
  }
}

function rank(item: string): number {
  const i = ITEM_ORDER.indexOf(item);
  return i === -1 ? ITEM_ORDER.length : i;
}

function esc(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!);
}
