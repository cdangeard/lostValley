import { TALENT_MAPS } from './talentIcons';

/**
 * Little pixel-art icons for the HUD, drawn from text maps so they need no
 * extra image file. Crops and villagers reuse the frames of entities.png.
 */

import { BUILDING_FRAMES } from './buildingFrames';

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
  o: '#d9731f', // orange
  O: '#f4a259', // light orange
  t: '#d8432f', // tomato red
  T: '#f08a72', // light tomato
  f: '#d33a4a', // strawberry
  P: '#c79a5b', // potato
  q: '#9a7340', // potato eye
  l: '#b9c7f2', // moon turnip
  L: '#7c8fd6', // moon turnip top
  a: '#f0a040', // amber
  v: '#8bbd5a', // green soup
  u: '#5a3fa8', // berry
  U: '#9a84e0', // light berry
  e: '#c0473a', // mushroom cap
  i: '#7fe0d4', // mist lantern glow
  I: '#d4fff6', // its bright heart
};

const MAPS: Record<string, string[]> = {
  ...TALENT_MAPS,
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
  navet: [
    '....kGk.....',
    '...kGgGk....',
    '....kgk.....',
    '..kkppkk....',
    '.kppcccck...',
    'kccccccccK..',
    'kccccccck...',
    '.kccccck....',
    '..kkcckk....',
    '....kk......',
  ],
  ble: [
    '.y..y..y....',
    'yYyyYyyYy...',
    '.yYyyYyY....',
    '..kyYyk.....',
    '..knnnk.....',
    '..kyyyk.....',
    '.kyy.yyk....',
    'kyy...yyk...',
  ],
  feve: [
    '.......kkk..',
    '......kGGgk.',
    '.....kGgggk.',
    '....kGgGgk..',
    '...kGgGgk...',
    '..kGgGgk....',
    '.kGggk......',
    'kgkk........',
  ],
  carotte: [
    '...G.G.G....',
    '....GgG.....',
    '....kgk.....',
    '...kOOok....',
    '...kOook....',
    '....kook....',
    '....kook....',
    '.....kok....',
    '.....kk.....',
  ],
  'pomme-de-terre': [
    '...kkkk.....',
    '..kPPPPk....',
    '.kPqPPPPk...',
    '.kPPPPqPk...',
    '.kPPPPPPk...',
    '..kPqPPk....',
    '...kkkk.....',
  ],
  tomate: [
    '....gGg.....',
    '..kkgGgkk...',
    '.kTtkgkttk..',
    'kTttttttttk.',
    'kttttttttk..',
    'kttttttttk..',
    '.kttttttk...',
    '..kkkkkk....',
  ],
  fraise: [
    '..gGkGg.....',
    '.kfgGgfk....',
    'kfYfffYfk...',
    'kfffYffk....',
    '.kfYffk.....',
    '..kffk......',
    '...kk.......',
  ],
  citrouille: [
    '.....kgk....',
    '..kkkkgkkk..',
    '.kOooOooOok.',
    'kOoooOoooOok',
    'kooooOoooook',
    'kooooOoooook',
    '.koooOoooOk.',
    '..kkkkkkkk..',
  ],
  'galette-de-ble': [
    '............',
    '...kkkkkk...',
    '.kkYyYyyYkk.',
    'kYyyyYyyyyyk',
    'kyyYyyyyYyyk',
    '.kkwwwwwwkk.',
    '...kkkkkk...',
  ],
  'tarte-aux-fraises': [
    '..f.f.f.....',
    '.kfkfkfkk...',
    'kWfWfWfWWk..',
    'kffffffffk..',
    'kWWWWWWWWk..',
    '.kwwwwwwk...',
    '..kkkkkk....',
  ],
  'pain-d-ambre': [
    '...kkkkk....',
    '..kaYaYak...',
    '.kaaaaaaak..',
    'kaYaaYaaYak.',
    'kaaaaaaaaak.',
    '.knnnnnnnk..',
    '..kkkkkkk...',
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
  eclair: [
    '...kkk',
    '..kYYk',
    '.kYYk.',
    'kYYYkk',
    'kkkYYk',
    '.kYYk.',
    '.kyk..',
    '.kk...',
  ],
  carnet: [
    '.kkkkkkkk.',
    'kWwwwwwwrk',
    'kWwwwwwwrk',
    'kWwyyyywwk',
    'kWwwwwwwwk',
    'kWwyyyywwk',
    'kWwwwwwwwk',
    'kcccccccck',
    '.kkkkkkkk.',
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

// Wild variants: the same shapes in stranger colours.
const recolour = (rows: string[], swap: Record<string, string>) =>
  rows.map((r) => [...r].map((ch) => swap[ch] ?? ch).join(''));
MAPS['navet-lune'] = recolour(MAPS.navet, { c: 'l', p: 'L', G: 'B', g: 'b', K: 'k' });
MAPS['ble-ambre'] = recolour(MAPS.ble, { y: 'a', Y: 'O', n: 'r' });
MAPS['feve-ronce'] = recolour(MAPS.feve, { G: 'p', g: 'r' });
MAPS.navet = recolour(MAPS.navet, { K: 'k' });

// Dishes in a wooden bowl: the filling and its specks change.
const bowl = (fill: string, speck = fill) => [
  '..c..c.c....',
  '.c..c.c.....',
  'kkkkkkkkkk..',
  `k${fill}${speck}${fill}${fill}${speck}${fill}${fill}${fill}k..`,
  `kw${fill}${fill}${speck}${fill}${fill}${fill}wk..`,
  '.kwwwwwwk...',
  '..kWwwWk....',
  '...kkkk.....',
];
MAPS['soupe-de-navet'] = bowl('c', 'G');
MAPS['ragout-de-feves'] = bowl('n', 'g');
MAPS['salade-du-jardin'] = bowl('G', 't');
MAPS['puree-au-lait'] = bowl('Y', 'c');
MAPS['veloute-de-citrouille'] = bowl('O', 'c');
MAPS['soupe-de-lune'] = bowl('l', 'L');
MAPS['chili-de-ronces'] = bowl('t', 'p');

// Gathered in the wild.
MAPS.baies = [
  '....g.....',
  '...gGg....',
  '..kkgkk...',
  '.kUukUuk..',
  '.kuukuuk..',
  'kUukkUuk..',
  'kuukkuuk..',
  '.kk..kk...',
];
MAPS.champignon = [
  '..kkkkk...',
  '.keeceek..',
  'keceeeeck.',
  'kkkkkkkkk.',
  '...kck....',
  '...kck....',
  '..kccck...',
  '..kkkkk...',
];
MAPS['fleur-des-pres'] = [
  '.kk.kk....',
  'kYYkppk...',
  'kYyYkpk...',
  '.kkgkk....',
  '...gk.....',
  '.kGgk.....',
  '..kgk.....',
  '...g......',
];
MAPS['spore-lumineuse'] = [
  '....I.....',
  '...kik....',
  '..kiIik...',
  '.kiIIIik..',
  '..kiIik...',
  '...kik....',
  '.I..k..I..',
  '..........',
];
MAPS['infusion-des-brumes'] = [
  '...I.I....',
  '....I.....',
  '.kkkkkkk..',
  '.kiiIiikkk',
  '.kiIIIik.k',
  '.kiiiiikkk',
  '..kiiik...',
  '...kkk....',
];
MAPS['confiture-de-baies'] = [
  '..kkkkk...',
  '..kcpck...',
  '.kkkkkkk..',
  '.kUuuuUk..',
  '.kuccuuk..',
  '.kuuuuUk..',
  '.kuuuuuk..',
  '..kkkkk...',
];
MAPS['tourte-forestiere'] = [
  '...e.e......',
  '..kkkkkkk...',
  '.kWWnWWnWk..',
  'kWnWWWWWnWk.',
  'kwwwwwwwwwk.',
  '.kWWWWWWWk..',
  '..kkkkkkk...',
];

export function hasIcon(name: string): boolean {
  return name in MAPS;
}

// Frames of entities.png that make good icons (see ValleyScene).
const SPRITE_FRAMES: Record<string, number> = {
  bram: 49,
  ysolde: 50,
  pimprenelle: 51,
  'chevre-lichen': 39,
  'loup-ronce': 40,
  'hibou-lanterne': 42,
};
const SHEET_FRAMES = 83; // frames in entities.png

/**
 * HTML for an item's icon at `px` pixels: a drawn icon, a frame of the
 * sprite sheet, or a seed pouch for seeds. Empty when nothing fits.
 */
export function iconHtml(item: string, px = 24): string {
  const style = `width:${px}px;height:${px}px`;
  const seedOf = item.startsWith('graine-') && item !== 'graine-oubli' ? item.slice('graine-'.length) : '';
  if (seedOf && MAPS[seedOf]) {
    // A pouch with what it grows peeking out.
    const peek = Math.round(px * 0.6);
    return `<span class="icon seed" style="${style}"><img alt="" src="${iconUrl('graine')}"><span class="peek"><img class="icon" alt="" src="${iconUrl(seedOf)}" style="width:${peek}px;height:${peek}px"></span></span>`;
  }
  if (SPRITE_FRAMES[item] !== undefined) return spriteHtml(item, px);
  const url = iconUrl(item);
  return url ? `<img class="icon" alt="" src="${url}" style="${style}">` : '';
}

/** A frame of entities.png, scaled to `px`. */
export function spriteHtml(name: string, px: number): string {
  const f = SPRITE_FRAMES[name];
  return f === undefined ? '' : frameHtml(f, px);
}

/** A building's picture, `cols` tiles wide, fitted in a square of `px`. */
export function buildingHtml(kind: string, cols: number, px: number): string {
  const frames = BUILDING_FRAMES[kind];
  if (!frames) return '';
  const rows = Math.ceil(frames.length / cols);
  const tile = Math.floor(px / Math.max(cols, rows));
  return `<span class="batiment" style="grid-template-columns:repeat(${cols},${tile}px)">${frames.map((f) => frameHtml(f, tile)).join('')}</span>`;
}

function frameHtml(f: number, px: number): string {
  return `<span class="icon sprite" style="width:${px}px;height:${px}px;background-size:${SHEET_FRAMES * px}px ${px}px;background-position:${-f * px}px 0"></span>`;
}
