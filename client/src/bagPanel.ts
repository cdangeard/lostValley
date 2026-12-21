import { iconHtml } from './icons';
import { itemLabel, itemNote, usableItems, type Content } from './content';
import { esc, stored } from './html';

/**
 * The bag page of the notebook: what can be taken in hand first, then the
 * materials. A click takes the item in hand; the line below says what it is for.
 */
export class BagPanel {
  private readonly panel = document.getElementById('sac')!;
  private bag: Record<string, number> = {};
  private selected = '';
  private shown = ''; // the item the line below is about
  private open = false;

  constructor(
    private readonly content: Content,
    private readonly rank: (item: string) => number,
    private readonly onTake: (item: string) => void,
  ) {
    const item = (ev: Event) => (ev.target as HTMLElement).closest<HTMLElement>('[data-item]')?.dataset.item;
    this.panel.addEventListener('click', (ev) => {
      const it = item(ev);
      if (!it) return;
      this.shown = it;
      if (usableItems(this.bag, this.content).some((s) => s.item === it)) this.onTake(it);
      this.render();
    });
    this.panel.addEventListener('pointerover', (ev) => {
      const it = item(ev);
      if (it && it !== this.shown) this.note((this.shown = it));
    });
  }

  show(open: boolean): void {
    this.open = open;
    if (open) this.render();
  }

  setBag(bag: Record<string, number>): void {
    this.bag = bag;
    this.render();
  }

  select(item: string): void {
    this.selected = item;
    this.render();
  }

  private render(): void {
    if (!this.open) return;
    const usable = usableItems(this.bag, this.content).map((s) => s.item);
    const rest = stored(this.bag)
      .filter((i) => !usable.includes(i))
      .sort((a, b) => this.rank(a) - this.rank(b));
    const cell = (i: string) =>
      `<button type="button" class="objet${i === this.selected ? ' en-main' : ''}" data-item="${esc(i)}" aria-label="${esc(itemLabel(i, this.content))}, ${this.bag[i]}">` +
      `${iconHtml(i, 32) || `<span class="name">${esc(itemLabel(i, this.content))}</span>`}<span class="count">${this.bag[i]}</span></button>`;
    const group = (title: string, items: string[]) =>
      items.length ? `<div class="title">${title}</div><div class="objets">${items.map(cell).join('')}</div>` : '';
    this.panel.innerHTML =
      (usable.length + rest.length
        ? group('À prendre en main', usable) + group('Matériaux', rest)
        : '<div class="empty">Ton sac est vide. Coupe, fauche, récolte : tout arrive ici.</div>') + '<div class="detail"></div>';
    this.note(this.bag[this.shown] ? this.shown : '');
  }

  private note(item: string): void {
    const el = this.panel.querySelector('.detail');
    if (!el) return;
    el.innerHTML = item
      ? `<b>${esc(itemLabel(item, this.content))}</b> ${esc(itemNote(item, this.content))}`
      : 'Si tu tombes, le sac est perdu : mets l’essentiel au coffre.';
  }
}
