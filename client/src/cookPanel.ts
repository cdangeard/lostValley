import { iconHtml } from './icons';
import { itemLabel, type Content } from './content';
import { recipeBook, type RecipeLine } from './cooking';

/**
 * The recipe book, opened by facing the pot: every dish with what it takes
 * and what it gives. A click (or 1–9) cooks it from the bag.
 */
export class CookPanel {
  private readonly panel = document.getElementById('cook')!;
  private bag: Record<string, number> = {};
  private meal = '';
  private lines: RecipeLine[] = [];

  constructor(
    private readonly content: Content,
    private readonly onCook: (dish: string) => void,
  ) {
    this.panel.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-dish]');
      if (el && !el.hasAttribute('disabled')) this.onCook(el.dataset.dish!);
    });
  }

  get open(): boolean {
    return this.panel.classList.contains('show');
  }

  show(open: boolean): void {
    this.panel.classList.toggle('show', open);
    if (open) this.render();
  }

  /** Cooks the i-th recipe of the book, if it can be. */
  pick(i: number): void {
    const line = this.lines[i];
    if (line?.ready) this.onCook(line.dish);
  }

  setBag(bag: Record<string, number>): void {
    this.bag = bag;
    if (this.open) this.render();
  }

  setMeal(meal: string): void {
    this.meal = meal;
    if (this.open) this.render();
  }

  private render(): void {
    this.lines = recipeBook(this.content, this.bag);
    const title = `<div class="title">Marmite · clique un plat pour le cuisiner</div>`;
    const today = this.meal
      ? `<div class="today">${iconHtml(this.meal, 20)}<span>Plat du jour : <b>${esc(itemLabel(this.meal, this.content))}</b>, son bonus dure jusqu’au matin.</span></div>`
      : `<div class="today empty">Rien mangé aujourd’hui. Un seul plat fait effet à la fois : le dernier mangé.</div>`;
    const rows = this.lines.map((l, i) => {
      const needs = l.ingredients
        .map((g) => {
          const short = g.have < g.need ? ' short' : '';
          const label = l.secret && g.have === 0 && !this.known(g.item) ? '?' : esc(g.label);
          return `<span class="need${short}">${iconHtml(g.item, 16)}${g.need} ${label}<small>${g.have}/${g.need}</small></span>`;
        })
        .join('');
      const icon = l.secret ? '<span class="secret">?</span>' : iconHtml(l.dish, 28);
      const key = i < 9 ? `<span class="key">${i + 1}</span>` : '';
      return (
        `<button type="button" class="recipe${l.ready ? ' ready' : ''}${l.secret ? ' hidden' : ''}" data-dish="${esc(l.dish)}"${l.ready ? '' : ' disabled'}>` +
        `${key}<span class="pic">${icon}</span><span class="body"><b>${esc(l.name)}</b>` +
        (l.effect ? ` <span class="effect">${esc(l.effect)}</span>` : '') +
        `<span class="desc">${esc(l.description)}</span><span class="needs">${needs}</span></span></button>`
      );
    });
    this.panel.innerHTML = title + today + rows.join('');
  }

  /** Common ingredients are always named; only the rare one stays a mystery. */
  private known(item: string): boolean {
    return !Object.values(this.content.cultures).some((c) => c.sauvage && c.recolte === item);
  }
}

function esc(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!);
}
