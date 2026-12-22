export function esc(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!);
}

/** The title bar of a side panel, with its cross. */
export function headHtml(title: string): string {
  return `<div class="tete"><span class="title">${esc(title)}</span><button type="button" class="fermer" data-close title="Fermer (Échap)" aria-label="Fermer">×</button></div>`;
}

/** An ingredient or material: its picture and have/need, named only when some is missing. */
export function needHtml(icon: string, label: string, have: number, need: number): string {
  const short = have < need;
  return `<span class="need${short ? ' short' : ''}" title="${esc(label)}">${icon}${short && label ? `${esc(label)} ` : ''}${Math.min(have, need)}/${need}</span>`;
}

/** The items a bag or chest really holds. */
export function stored(items: Record<string, number>): string[] {
  return Object.keys(items).filter((k) => items[k] > 0);
}
