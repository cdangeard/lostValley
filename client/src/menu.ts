/**
 * The notebook: one window for every menu, with a tab per page. The talents
 * keep their own full screen, under the same tabs.
 */
export type Page = 'sac' | 'construire' | 'talents' | 'villageois' | 'aide';

export const PAGES: { id: Page; label: string; key: string }[] = [
  { id: 'sac', label: 'Sac', key: 'I' },
  { id: 'construire', label: 'Construire', key: 'B' },
  { id: 'talents', label: 'Talents', key: 'T' },
  { id: 'villageois', label: 'Villageois', key: 'R' },
  { id: 'aide', label: 'Aide', key: 'H' },
];

export class Menu {
  private readonly root = document.getElementById('carnet')!;
  private readonly tabs = document.getElementById('onglets')!;
  private readonly button = document.getElementById('ouvrir-carnet')!;
  private readonly hud = document.getElementById('hud')!;
  private current: Page | null = null;
  private last: Page = 'sac';

  /** onPage: a tab, the notebook button or the cross was pressed (null: close). */
  constructor(onPage: (page: Page | null) => void) {
    this.tabs.innerHTML =
      PAGES.map(
        (p) =>
          `<button type="button" role="tab" data-page="${p.id}" title="${p.label} (${p.key})">${p.label}` +
          `<span class="touche">${p.key}</span><span class="badge"></span></button>`,
      ).join('') + `<button type="button" class="fermer" data-page="" title="Fermer (Échap)" aria-label="Fermer">×</button>`;
    this.tabs.addEventListener('click', (ev) => {
      const el = (ev.target as HTMLElement).closest<HTMLElement>('[data-page]');
      if (!el) return;
      const page = (el.dataset.page || null) as Page | null;
      if (page !== this.current) onPage(page);
    });
    this.button.addEventListener('click', () => onPage(this.current ? null : this.last));
  }

  get page(): Page | null {
    return this.current;
  }

  /** The page Tab opens again: the last one looked at. */
  get lastPage(): Page {
    return this.last;
  }

  show(page: Page | null): void {
    this.current = page;
    if (page) this.last = page;
    this.root.classList.toggle('show', !!page);
    this.root.classList.toggle('plein', page === 'talents');
    this.hud.classList.toggle('carnet-ouvert', !!page);
    this.button.setAttribute('aria-expanded', String(!!page));
    for (const el of this.root.querySelectorAll<HTMLElement>('.page')) el.classList.toggle('show', el.dataset.pageOf === page);
    for (const el of this.tabs.querySelectorAll<HTMLElement>('[role=tab]')) {
      el.setAttribute('aria-selected', String(el.dataset.page === page));
    }
  }

  /** A small count on a tab and on the notebook itself, e.g. talent points to place. */
  setBadge(page: Page, n: number): void {
    const text = n > 0 ? String(n) : '';
    for (const el of [this.tabs.querySelector(`[data-page=${page}] .badge`), this.button.querySelector('.badge')]) {
      if (el) el.textContent = text;
    }
  }
}
