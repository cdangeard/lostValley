import Phaser from 'phaser';
import { MistField } from './mistField';

export { MistField, mistSight } from './mistField';

/**
 * The Bois des Brumes. A hidden tile layer "brume" marks where the mist lies.
 * In it the player sees only a few tiles around them; what they have seen
 * stays explored and the mist thins there for good. The server keeps the
 * same record (world.Domain.explore) and sends it once, in Welcome.
 */

export const LAYER_MIST = 'brume';
const TILE = 16;
/** Fog canvas pixels per tile: enough for a soft hole around the player. */
const RES = 4;
const CLEAR = 0.04; // right around the player

/** The mist of a tilemap, or null when it has none. */
export function mistFromMap(map: Phaser.Tilemaps.Tilemap): MistField | null {
  const layer = map.getLayer(LAYER_MIST);
  if (!layer) return null;
  const mist = new Uint8Array(map.width * map.height);
  let any = false;
  layer.data.forEach((row, y) =>
    row.forEach((t, x) => {
      if (t && t.index > 0) {
        mist[y * map.width + x] = 1;
        any = true;
      }
    }),
  );
  return any ? new MistField(map.width, map.height, mist) : null;
}

/**
 * The fog drawn over the wood: a veil, thick where nobody has looked and thin
 * where the player has been, cleared in a soft circle around them, with
 * banks of fog drifting through it.
 */
export class MistLayer {
  private base: HTMLCanvasElement; // one pixel per tile
  private tex: Phaser.Textures.CanvasTexture;
  private wisps: Phaser.GameObjects.TileSprite[] = [];
  private lastX = NaN;
  private lastY = NaN;
  private lastR = NaN;
  private dirty = true;

  constructor(
    scene: Phaser.Scene,
    readonly field: MistField,
  ) {
    this.base = document.createElement('canvas');
    this.base.width = field.w;
    this.base.height = field.h;
    const tex = scene.textures.createCanvas('mist-veil', field.w * RES, field.h * RES);
    if (!tex) throw new Error('mist: no canvas texture');
    this.tex = tex;
    tex.setFilter(Phaser.Textures.FilterMode.LINEAR);
    scene.add
      .image(0, 0, 'mist-veil')
      .setOrigin(0)
      .setScale(TILE / RES)
      .setDepth(1.9e6)
      .setTint(0xc9d2d6);
    if (scene.game.renderer.type === Phaser.WEBGL) {
      // Banks of fog that drift, only where the veil is.
      const w = field.w * TILE;
      const h = field.h * TILE;
      const mask = scene.make
        .image({ x: 0, y: 0, key: 'mist-veil', add: false })
        .setOrigin(0)
        .setScale(TILE / RES)
        .createBitmapMask();
      for (const [alpha, scale] of [
        [0.55, 3],
        [0.4, 2],
      ]) {
        const s = scene.add.tileSprite(0, 0, w / scale, h / scale, 'mist').setOrigin(0).setScale(scale).setDepth(1.9e6 + 1).setAlpha(alpha);
        s.setMask(mask);
        this.wisps.push(s);
      }
    }
    this.redrawBase();
  }

  /** The record changed: redraw it. */
  invalidate(): void {
    this.dirty = true;
  }

  /** (x, y): the player, in world pixels; r: their sight in tiles. */
  update(delta: number, x: number, y: number, r: number): void {
    this.wisps.forEach((s, i) => {
      s.tilePositionX += delta * (i === 0 ? 0.004 : -0.0025);
      s.tilePositionY += delta * (i === 0 ? 0.0012 : 0.0006);
    });
    if (this.dirty) {
      this.redrawBase();
      this.dirty = false;
      this.lastX = NaN;
    }
    if (Math.abs(x - this.lastX) < 0.5 && Math.abs(y - this.lastY) < 0.5 && r === this.lastR) return;
    this.lastX = x;
    this.lastY = y;
    this.lastR = r;
    const ctx = this.tex.getContext();
    const W = this.field.w * RES;
    const H = this.field.h * RES;
    ctx.globalCompositeOperation = 'copy';
    ctx.imageSmoothingEnabled = true;
    // Blurred, so the mist's edge follows no tile.
    ctx.filter = `blur(${RES * 1.2}px)`;
    ctx.drawImage(this.base, 0, 0, W, H);
    ctx.filter = 'none';
    // The player's clearing: fog thins to almost nothing within sight.
    const cx = (x / TILE) * RES;
    const cy = (y / TILE) * RES;
    const rad = (r + 0.6) * RES;
    const g = ctx.createRadialGradient(cx, cy, 0, cx, cy, rad);
    g.addColorStop(0, `rgba(0,0,0,${1 - CLEAR})`);
    g.addColorStop(Math.max(0, (r - 1.2) / (r + 0.6)), `rgba(0,0,0,${1 - CLEAR})`);
    g.addColorStop(1, 'rgba(0,0,0,0)');
    ctx.globalCompositeOperation = 'destination-out';
    ctx.fillStyle = g;
    ctx.fillRect(cx - rad, cy - rad, rad * 2, rad * 2);
    ctx.globalCompositeOperation = 'source-over';
    this.tex.refresh();
    this.tex.setFilter(Phaser.Textures.FilterMode.LINEAR);
  }

  private redrawBase(): void {
    const { w, h } = this.field;
    const ctx = this.base.getContext('2d')!;
    const img = ctx.createImageData(w, h);
    for (let y = 0; y < h; y++) {
      for (let x = 0; x < w; x++) {
        const i = (y * w + x) * 4;
        img.data[i] = img.data[i + 1] = img.data[i + 2] = 255;
        img.data[i + 3] = Math.round(this.field.thickness(x, y) * 255);
      }
    }
    ctx.putImageData(img, 0, 0);
  }
}
