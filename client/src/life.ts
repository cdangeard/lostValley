import Phaser from 'phaser';

/**
 * Small life around the player: butterflies by day, fireflies at night,
 * petals, leaves or snow falling with the season, rings of rain on the
 * ground, and the bits that fly when a tool strikes. All of it is only for
 * the eye: the server knows nothing of it.
 */

/** What bursts from a struck or picked thing: the colours of its bits. */
export const BITS = {
  wood: [0xc79e62, 0x85583c, 0x74b84c, 0x479244],
  stone: [0xe2e6d4, 0x9aa4a8, 0x535a70],
  leaf: [0xaeda66, 0x74b84c, 0x2c6c44],
  soil: [0x996a46, 0x623c30, 0xb58658],
  water: [0xb4e2ea, 0x78b6d0, 0x4a88b4],
  gold: [0xfffbd0, 0xfde58a, 0xf4c452],
  dust: [0xe6c892, 0xd7b27c],
} as const;
export type Bits = keyof typeof BITS;

const WINGS = [0xfcfcf4, 0xf8a848, 0x90a8e4, 0xf4aec2, 0xfde58a];
const FALLING: Record<string, { tints: number[]; every: number }> = {
  Printemps: { tints: [0xfcd6da, 0xf0b4c6, 0xfff2ee], every: 520 },
  Été: { tints: [0xe8ee92, 0xfbf6e0], every: 900 },
  Automne: { tints: [0xe2842e, 0xbf5a30, 0xf4b044, 0xaa3e36], every: 170 },
  Hiver: { tints: [0xffffff], every: 700 },
};

interface Flutter {
  obj: Phaser.GameObjects.Image;
  tx: number;
  ty: number;
  phase: number;
}

export class Life {
  private butterflies: Flutter[] = [];
  private flies: Flutter[] = [];
  private bits = new Map<Bits, Phaser.GameObjects.Particles.ParticleEmitter>();
  private smokes = new Map<string, Phaser.GameObjects.Particles.ParticleEmitter>();
  private nextFall = 0;
  private nextDrop = 0;

  constructor(private scene: Phaser.Scene) {
    this.makeTextures();
    for (let i = 0; i < 6; i++) {
      const obj = scene.add.image(0, 0, 'wing0').setTint(WINGS[i % WINGS.length]).setDepth(1.7e6).setVisible(false);
      this.butterflies.push({ obj, tx: 0, ty: 0, phase: i * 1.7 });
    }
    for (let i = 0; i < 16; i++) {
      const obj = scene.add.image(0, 0, 'firefly').setBlendMode(Phaser.BlendModes.ADD).setDepth(2e6 + 0.6).setVisible(false);
      this.flies.push({ obj, tx: 0, ty: 0, phase: i * 2.3 });
    }
  }

  update(time: number, delta: number, sky: { season: string; rain: boolean; dark: number }): void {
    const view = this.scene.cameras.main.worldView;
    const winter = sky.season === 'Hiver';
    const day = sky.dark < 0.15 && !sky.rain && !winter;
    for (const b of this.butterflies) {
      b.obj.setVisible(day);
      if (!day) continue;
      this.wander(b, view, delta, 0.022);
      const open = Math.floor(time / 110 + b.phase * 3) % 2;
      b.obj.setTexture(open ? 'wing0' : 'wing1');
      b.obj.y += Math.sin(time / 160 + b.phase) * 0.25;
    }
    const night = sky.dark > 0.3 && !sky.rain && !winter;
    for (const f of this.flies) {
      f.obj.setVisible(night);
      if (!night) continue;
      this.wander(f, view, delta, 0.008);
      const blink = Math.sin(time / 700 + f.phase);
      f.obj.setAlpha(Math.max(0, blink) * Math.min(1, sky.dark * 1.8));
    }
    if (time >= this.nextFall) {
      const f = FALLING[sky.season] ?? FALLING.Été;
      this.nextFall = time + f.every * (0.5 + Math.random());
      this.fall(view, f.tints, winter);
    }
    // Rain rings on the ground; in winter the rain is snow.
    if (sky.rain && time >= this.nextDrop) {
      this.nextDrop = time + 26;
      if (winter) this.fall(view, FALLING.Hiver.tints, true);
      else this.ring(view);
    }
  }

  /** Bits flying from (x, y), drawn over what stands there. */
  burst(kind: Bits, x: number, y: number, n = 7): void {
    let e = this.bits.get(kind);
    if (!e) {
      e = this.scene.add.particles(0, 0, 'bit', {
        speed: { min: 18, max: 62 },
        angle: { min: 200, max: 340 },
        gravityY: 190,
        lifespan: { min: 260, max: 520 },
        scale: { start: 1, end: 0.5 },
        alpha: { start: 1, end: 0, ease: 'Quad.In' },
        tint: [...BITS[kind]],
        emitting: false,
      });
      this.bits.set(kind, e);
    }
    e.setDepth(y + 24);
    e.explode(n, x, y);
  }

  /** Smoke or steam rising from (x, y), until stopSmoke(key). */
  smoke(key: string, x: number, y: number, depth: number, tint: number): void {
    if (this.smokes.has(key)) return;
    const e = this.scene.add.particles(x, y, 'puff', {
      speedY: { min: -13, max: -8 },
      speedX: { min: 1, max: 5 },
      lifespan: 2300,
      frequency: 420,
      scale: { start: 0.45, end: 1.25 },
      alpha: { start: 0.5, end: 0 },
      tint,
    });
    e.setDepth(depth);
    this.smokes.set(key, e);
  }

  stopSmoke(key: string): void {
    this.smokes.get(key)?.destroy();
    this.smokes.delete(key);
  }

  private wander(f: Flutter, view: Phaser.Geom.Rectangle, delta: number, speed: number): void {
    const { obj } = f;
    const far = obj.x < view.x - 40 || obj.x > view.right + 40 || obj.y < view.y - 40 || obj.y > view.bottom + 40;
    if (far) obj.setPosition(view.x + Math.random() * view.width, view.y + Math.random() * view.height);
    const dx = f.tx - obj.x;
    const dy = f.ty - obj.y;
    const d = Math.hypot(dx, dy);
    if (far || d < 4 || d > 160) {
      f.tx = obj.x + (Math.random() - 0.5) * 90;
      f.ty = obj.y + (Math.random() - 0.5) * 60;
      return;
    }
    obj.x += (dx / d) * speed * delta;
    obj.y += (dy / d) * speed * delta;
  }

  private fall(view: Phaser.Geom.Rectangle, tints: number[], snow: boolean): void {
    const x = view.x + Math.random() * (view.width + 60) - 20;
    const y = view.y - 6 + Math.random() * view.height * 0.7;
    const o = this.scene.add
      .image(x, y, snow ? 'flake' : 'petal')
      .setTint(tints[Math.floor(Math.random() * tints.length)])
      .setDepth(1.7e6)
      .setAlpha(0);
    const life = 3200 + Math.random() * 1800;
    this.scene.tweens.add({ targets: o, alpha: { from: 0, to: 0.95 }, duration: 350 });
    this.scene.tweens.add({ targets: o, x: x - 26 - Math.random() * 30, duration: life, ease: 'Sine.InOut' });
    this.scene.tweens.add({
      targets: o,
      y: y + 50 + Math.random() * 36,
      angle: snow ? 0 : 200 * (Math.random() - 0.5),
      duration: life,
      onComplete: () => {
        this.scene.tweens.add({ targets: o, alpha: 0, duration: 700, onComplete: () => o.destroy() });
      },
    });
  }

  private ring(view: Phaser.Geom.Rectangle): void {
    const o = this.scene.add
      .image(Math.round(view.x + Math.random() * view.width), Math.round(view.y + Math.random() * view.height), 'ring')
      .setDepth(0.4)
      .setAlpha(0.75)
      .setScale(0.4);
    this.scene.tweens.add({ targets: o, scale: 1, alpha: 0, duration: 330, onComplete: () => o.destroy() });
  }

  /** Tiny pictures, one character per pixel. */
  private makeTextures(): void {
    const draw = (key: string, rows: string[], colors: Record<string, [number, number]>) => {
      if (this.scene.textures.exists(key)) return;
      const g = this.scene.add.graphics();
      rows.forEach((row, y) =>
        [...row].forEach((ch, x) => {
          const c = colors[ch];
          if (c) g.fillStyle(c[0], c[1]).fillRect(x, y, 1, 1);
        }),
      );
      g.generateTexture(key, rows[0].length, rows.length);
      g.destroy();
    };
    const white: Record<string, [number, number]> = { X: [0xffffff, 1], o: [0xc8c8d8, 1], '#': [0x2c1f28, 1], '.': [0xffffff, 0.35] };
    draw('wing0', ['X   X', 'XX#XX', 'oX#Xo', ' o#o '], white);
    draw('wing1', [' X X ', ' X#X ', ' o#o ', '  #  '], white);
    draw('petal', ['XX ', 'oXX'], white);
    draw('flake', ['XX', 'XX'], white);
    draw('bit', ['XX', 'Xo'], white);
    draw('ring', [' .XXX. ', 'X     X', ' .XXX. '], white);
    draw('puff', ['  XXX  ', ' XXXXX ', 'XXXXXXX', 'XXXXXXX', ' XXXXX ', '  XXX  '], white);
    const fly: Record<string, [number, number]> = { X: [0xfdffc0, 1], o: [0xd8f070, 0.6], '.': [0xa8d850, 0.25] };
    draw('firefly', ['  .  ', ' .o. ', '.oXo.', ' .o. ', '  .  '], fly);
  }
}
