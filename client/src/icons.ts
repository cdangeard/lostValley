/**
 * Little pixel-art icons for the HUD, drawn from text maps so they need no
 * extra image file. Crops and villagers reuse the frames of entities.png.
 */

const PALETTE: Record<string, string> = {
  k: '#2b1d14', // outline
  w: '#8a5a2e', // wood
  W: '#c99050', // light wood
  m: '#7d8a96', // metal
  M: '#d3dbe2', // light metal
  g: '#4f8a3e', // green
  G: '#9ccf6a', // light green
  s: '#857e70', // stone
  S: '#bdb5a3', // light stone
  b: '#3f6fa8', // blue
  B: '#8fc1e8', // light blue
  y: '#d9a93a', // gold
  Y: '#f3d27a', // light gold
  r: '#b8473a', // red
  p: '#e88aa0', // pink
  c: '#efe2c0', // cream
  n: '#6b4426', // brown
  d: '#3b3640', // dark
};

const MAPS: Record<string, string[]> = {
  houe: [
    '.......kkkk.',
    '......kMMmk.',
    '.....kwkkmk.',
    '....kwk..kk.',
    '...kwk......',
    '..kwk.......',
    '.kWk........',
    'kWk.........',
    'kk..........',
  ],
  arrosoir: [
    '...kkkk.....',
    '..k....k....',
    '.kkkkkkkk...',
    'kBbbbbbbk..k',
    'kBbbbbbbkkkk',
    'kBbbbbbbbkk.',
    'kbbbbbbbk...',
    'kbbbbbbbk...',
    '.kkkkkkk....',
  ],
  faux: [
    '..kkkkkk....',
    '.kMMMMMmkk..',
    'kmkkkkkkWk..',
    'kk.....kwk..',
    '.......kWk..',
    '.......kwk..',
    '......kWk...',
    '......kwk...',
    '.....kWk....',
    '.....kk.....',
  ],
  hache: [
    '....kkk.....',
    '...kMMmk....',
    '..kMmmmkk...',
    '..kMmmkWk...',
    '...kkkkwk...',
    '......kWk...',
    '......kwk...',
    '......kWk...',
    '......kwk...',
    '......kkk...',
  ],
  pioche: [
    '..kkkkkkk...',
    '.kMMMMMMmk..',
    'kmkkkWkkkmk.',
    'kk..kwk..kk.',
    '....kWk.....',
    '....kwk.....',
    '....kWk.....',
    '....kwk.....',
    '....kkk.....',
  ],
  bois: [
    '..kkkkkkkk..',
    '.kWwwwwwwnk.',
    'kWcWkwwwwnk.',
    'kWWWkwwwwnk.',
    'kWcWkwwwwnk.',
    '.kWwwwwwwnk.',
    '..kkkkkkkk..',
  ],
  pierre: [
    '...kkkk.....',
    '..kSSSskk...',
    '.kSSsssssk..',
    'kSSssssssk..',
    'kSssssssssk.',
    'kssssssssk..',
    '.kkkkkkkk...',
  ],
  fibre: [
    '.k..k..k....',
    '.Gk.Gk.Gk...',
    '.kGkGkGk....',
    '..kGGGk.....',
    '..kyyyk.....',
    '..kGgGk.....',
    '..kgGgk.....',
    '...kkk......',
  ],
  ration: [
    '..kkkkkk....',
    '.krrnrrrk...',
    'krnrrrnrk...',
    'krrrnrrrrk..',
    '.krnrrrnrk..',
    '..kkkkkkk...',
  ],
  'lait-de-chevre': [
    '...kkk......',
    '...kWk......',
    '..kcck......',
    '.kcccck.....',
    '.kcccck.....',
    '.kBBBBk.....',
    '.kcccck.....',
    '..kkkk......',
  ],
  'dent-de-rongeur': [
    '..kkkk......',
    '.kcccck.....',
    '.kcccck.....',
    '..kcck......',
    '..kcck......',
    '...kk.......',
  ],
  'plume-noire': [
    '......kk....',
    '.....kddk...',
    '....kddk....',
    '...kddk.....',
    '..kddk......',
    '.kddk.......',
    '.kk.........',
    'k...........',
  ],
  epine: [
    '.....k......',
    '....kgk.....',
    '....kgk.....',
    '...kgGgk....',
    '...kgGgk....',
    '..kggggk....',
    '..kkkkkk....',
  ],
  'eclat-de-carapace': [
    '...kkk......',
    '..kBbbk.....',
    '.kBbbdbk....',
    '.kbbdbbk....',
    '..kbbbk.....',
    '...kkk......',
  ],
  'graine-oubli': [
    '..kkk.......',
    '.kdddk......',
    'kdpdddk.....',
    'kddddk......',
    '.kddk.......',
    '..kk........',
  ],
  'bouquet-de-lierre': [
    '.kk.kk......',
    'kppkppk.....',
    'kpkkpkk.....',
    '.kGgGk......',
    '..kgk.......',
    '..kyk.......',
    '..kgk.......',
    '...k........',
  ],
  'pendentif-des-racines': [
    'kk....kk....',
    '.k....k.....',
    '..k..k......',
    '..kkkk......',
    '.kyYYyk.....',
    '.kYgGYk.....',
    '.kyYYyk.....',
    '..kkkk......',
  ],
  graine: [
    '...kk.......',
    '..kWWk......',
    '.kwWWwk.....',
    'kwwwwwwk....',
    'kwWwwwwk....',
    'kwwwwwwk....',
    '.kkkkkk.....',
  ],
  coeur: [
    '.kk.kk.',
    'krrkrrk',
    'krrrrrk',
    '.krrrk.',
    '..krk..',
    '...k...',
  ],
  'coeur-vide': [
    '.kk.kk.',
    'kddkddk',
    'kdddddk',
    '.kdddk.',
    '..kdk..',
    '...k...',
  ],
  goutte: [
    '..k..',
    '.kBk.',
    'kBbbk',
    'kbbbk',
    '.kkk.',
  ],
  soleil: [
    '...y...',
    '.y.Y.y.',
    '..YYY..',
    'yYYYYYy',
    '..YYY..',
    '.y.Y.y.',
    '...y...',
  ],
  pluie: [
    '..kkk..',
    '.kSSSkk',
    'kSSSSSk',
    '.kkkkk.',
    '.B.B.B.',
    'B.B.B..',
  ],
  lune: [
    '..kkk..',
    '.kYYk..',
    'kYYk...',
    'kYYk...',
    'kYYYk..',
    '.kYYYk.',
    '..kkk..',
  ],
};

const urls = new Map<string, string>();

/** A data URL for the icon, or '' when there is none. */
export function iconUrl(name: string): string {
  if (urls.has(name)) return urls.get(name)!;
  const rows = MAPS[name];
  if (!rows || typeof document === 'undefined') return '';
  const w = Math.max(...rows.map((r) => r.length));
  const canvas = document.createElement('canvas');
  canvas.width = w;
  canvas.height = rows.length;
  const ctx = canvas.getContext('2d');
  if (!ctx) return '';
  rows.forEach((row, y) =>
    [...row].forEach((ch, x) => {
      const col = PALETTE[ch];
      if (!col) return;
      ctx.fillStyle = col;
      ctx.fillRect(x, y, 1, 1);
    }),
  );
  const url = canvas.toDataURL();
  urls.set(name, url);
  return url;
}

export function hasIcon(name: string): boolean {
  return name in MAPS;
}

// Frames of entities.png that make good icons (see ValleyScene).
const SPRITE_FRAMES: Record<string, number> = {
  navet: 16,
  ble: 17,
  feve: 18,
  'navet-lune': 19,
  'ble-ambre': 20,
  'feve-ronce': 21,
  bram: 49,
  ysolde: 50,
  pimprenelle: 51,
};
const SHEET_FRAMES = 52;

/**
 * HTML for an item's icon at `px` pixels: a drawn icon, a frame of the
 * sprite sheet, or a seed pouch for seeds. Empty when nothing fits.
 */
export function iconHtml(item: string, px = 24): string {
  const style = `width:${px}px;height:${px}px`;
  const seedOf = item.startsWith('graine-') && item !== 'graine-oubli' ? item.slice('graine-'.length) : '';
  if (seedOf && SPRITE_FRAMES[seedOf] !== undefined) {
    // A pouch with the crop peeking out.
    return `<span class="icon seed" style="${style}"><img alt="" src="${iconUrl('graine')}"><span class="peek">${spriteHtml(seedOf, Math.round(px * 0.6))}</span></span>`;
  }
  if (SPRITE_FRAMES[item] !== undefined) return spriteHtml(item, px);
  const url = iconUrl(item);
  return url ? `<img class="icon" alt="" src="${url}" style="${style}">` : '';
}

/** A frame of entities.png, scaled to `px`. */
export function spriteHtml(name: string, px: number): string {
  const f = SPRITE_FRAMES[name];
  if (f === undefined) return '';
  return `<span class="icon sprite" style="width:${px}px;height:${px}px;background-size:${SHEET_FRAMES * px}px ${px}px;background-position:${-f * px}px 0"></span>`;
}
