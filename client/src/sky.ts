import Phaser from 'phaser';

/**
 * The light of the valley. One picture the size of the view is filled with
 * the colour of the hour, lights are added to it, and it multiplies the
 * scene: colours stay rich at night, and lamps bring the day's back.
 */

type RGB = [number, number, number];

// The colour of the light through the day: [hour, colour].
const HOURS: [number, RGB][] = [
  [0, [92, 110, 190]],
  [4.5, [92, 110, 190]],
  [5.6, [146, 128, 190]],
  [6.4, [255, 200, 172]],
  [7.6, [255, 240, 220]],
  [9, [255, 255, 255]],
  [16, [255, 255, 255]],
  [17.6, [255, 232, 192]],
  [18.8, [255, 190, 142]],
  [19.8, [196, 136, 172]],
  [21, [108, 120, 196]],
  [24, [92, 110, 190]],
];

/** The colour the scene is multiplied by at a minute of the day. */
export function ambient(minute: number, rain: boolean): RGB {
  const h = (((minute / 60) % 24) + 24) % 24;
  let i = 1;
  while (i < HOURS.length - 1 && HOURS[i][0] <= h) i++;
  const [h0, a] = HOURS[i - 1];
  const [h1, b] = HOURS[i];
  const k = Math.max(0, Math.min(1, (h - h0) / (h1 - h0)));
  const wet: RGB = rain ? [0.76, 0.84, 0.94] : [1, 1, 1];
  return [0, 1, 2].map((c) => Math.round((a[c] + (b[c] - a[c]) * k) * wet[c])) as RGB;
}

/** A light this frame: where, how far it reaches (px), its colour and strength. */
export interface Light {
  x: number;
  y: number;
  r: number;
  color: number;
  power: number;
}

const LIGHT_PX = 128; // the light texture's size
const MARGIN = 8;

export class Sky {
  private tex: Phaser.Textures.CanvasTexture | null;
  private veil: Phaser.GameObjects.Image;
  private clouds: Phaser.GameObjects.TileSprite;
  private lamps = new Map<number, HTMLCanvasElement>(); // the light picture, by colour
  private w = 0;
  private h = 0;

  constructor(private scene: Phaser.Scene) {
    // A small canvas, one pixel per world pixel: about 440 × 280.
    this.tex = scene.textures.createCanvas('sky', 16, 16);
    this.veil = scene.add.image(0, 0, 'sky').setOrigin(0).setDepth(2e6).setBlendMode(Phaser.BlendModes.MULTIPLY);
    this.clouds = scene.add.tileSprite(0, 0, 16, 16, 'clouds').setOrigin(0).setDepth(1.8e6).setAlpha(0);
  }

  /** dark: how far the night has fallen (clock.darkness), for the clouds' shadows. */
  update(time: number, color: RGB, dark: number, overcast: boolean, lights: Light[]): void {
    const view = this.scene.cameras.main.worldView;
    const x = Math.floor(view.x) - MARGIN;
    const y = Math.floor(view.y) - MARGIN;
    const w = Math.ceil(view.width) + MARGIN * 2;
    const h = Math.ceil(view.height) + MARGIN * 2;
    if (w !== this.w || h !== this.h) {
      this.w = w;
      this.h = h;
      this.tex?.setSize(w, h);
      this.veil.setTexture('sky').setSize(w, h);
      this.clouds.setSize(w, h);
    }
    // The shadows of clouds drift over the ground, anchored to the world.
    this.clouds.setPosition(x, y).setTilePosition(x - time * 0.007, y - time * 0.0025);
    this.clouds.setAlpha(overcast ? 0 : 0.13 * Math.max(0, 1 - dark * 2));

    const bright = color.every((c) => c >= 254);
    this.veil.setVisible(!bright);
    if (bright || !this.tex) return;
    this.veil.setPosition(x, y);
    const ctx = this.tex.getContext();
    ctx.globalCompositeOperation = 'source-over';
    ctx.globalAlpha = 1;
    ctx.fillStyle = `rgb(${color.join(',')})`;
    ctx.fillRect(0, 0, w, h);
    ctx.globalCompositeOperation = 'lighter';
    ctx.imageSmoothingEnabled = false;
    for (const l of lights) {
      if (l.power <= 0.01 || l.x + l.r < x || l.y + l.r < y || l.x - l.r > x + w || l.y - l.r > y + h) continue;
      ctx.globalAlpha = Math.min(1, l.power);
      ctx.drawImage(this.lamp(l.color), Math.round(l.x - l.r - x), Math.round(l.y - l.r - y), l.r * 2, l.r * 2);
    }
    ctx.globalAlpha = 1;
    this.tex.refresh();
  }

  /** A round light that falls off in small steps, checkered where they meet. */
  private lamp(color: number): HTMLCanvasElement {
    const known = this.lamps.get(color);
    if (known) return known;
    const c = document.createElement('canvas');
    c.width = c.height = LIGHT_PX;
    const ctx = c.getContext('2d')!;
    const img = ctx.createImageData(LIGHT_PX, LIGHT_PX);
    const steps = 22;
    for (let y = 0; y < LIGHT_PX; y++) {
      for (let x = 0; x < LIGHT_PX; x++) {
        const d = Math.hypot(x + 0.5 - LIGHT_PX / 2, y + 0.5 - LIGHT_PX / 2) / (LIGHT_PX / 2);
        const v = Math.max(0, 1 - d) ** 1.6;
        const i = (y * LIGHT_PX + x) * 4;
        img.data[i] = color >> 16;
        img.data[i + 1] = (color >> 8) & 0xff;
        img.data[i + 2] = color & 0xff;
        img.data[i + 3] = Math.round((Math.floor(v * steps + ((x + y) % 2) * 0.5) / steps) * 235);
      }
    }
    ctx.putImageData(img, 0, 0);
    this.lamps.set(color, c);
    return c;
  }
}
