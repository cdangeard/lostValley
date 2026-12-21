import Phaser from 'phaser';

/**
 * The valley's painted scenery (see server/cmd/genassets/scenery.go): the
 * ground painted pixel by pixel over animated water, the river's current,
 * leaves and foam drifting down it, the giant tree of the first camp, and the
 * soft shadows things cast. The tile map underneath keeps the game's logic.
 */

const TILE = 16;
const MARKER_GIANT = 'arbre-geant';
const MARKER_RIVER = 'riviere';
// giant-tree.png: 208 × 208, trunk foot at (104, 196).
const GIANT = { w: 208, h: 208, footX: 104, footY: 196 };
const CURRENT = 0.02; // px per ms, down the river
const DRIFT_EVERY = 650; // ms between two things set adrift

interface Drifter {
  obj: Phaser.GameObjects.Image;
  s: number; // distance along the river
  side: number; // offset from the river's middle
  speed: number;
  phase: number;
}

/** Something tall the player can walk behind: its leaves fade out then. */
export interface Tall {
  sprite: Phaser.GameObjects.Image | Phaser.GameObjects.Sprite;
  /** The crown, in world pixels. */
  crown: Phaser.Geom.Rectangle;
}

export function loadScenery(load: Phaser.Loader.LoaderPlugin): void {
  load.image('ground', 'tiles/ground.png');
  load.image('river-mask', 'tiles/river-mask.png');
  load.image('water', 'tiles/water.png');
  load.image('pond', 'tiles/pond.png');
  load.image('ripples', 'tiles/ripples.png');
  load.image('mist', 'tiles/mist.png');
  load.image('clouds', 'tiles/clouds.png');
  load.image('giant-tree', 'sprites/giant-tree.png');
}

export class Scenery {
  readonly talls: Tall[] = [];
  /** Where the lantern of the giant tree's hollow hangs, if there is one. */
  readonly lantern: { x: number; y: number } | null = null;
  private ground: Phaser.GameObjects.Image;
  private look = 'ground';
  private river: Phaser.GameObjects.TileSprite;
  private riverGlints: Phaser.GameObjects.TileSprite;
  private pond: Phaser.GameObjects.TileSprite;
  private pondGlints: Phaser.GameObjects.TileSprite;
  private line: { x: number; y: number; at: number }[] = [];
  private drifters: Drifter[] = [];
  private nextDrift = 0;

  constructor(
    private scene: Phaser.Scene,
    map: Phaser.Tilemaps.Tilemap,
    markers: Phaser.Types.Tilemaps.TiledObject[],
  ) {
    const w = map.widthInPixels;
    const h = map.heightInPixels;
    const add = scene.add;
    // Still water everywhere under the ground; the current only on the river.
    this.pond = add.tileSprite(0, 0, w, h, 'pond').setOrigin(0).setDepth(-6);
    this.pondGlints = add.tileSprite(0, 0, w, h, 'ripples').setOrigin(0).setDepth(-5).setAlpha(0.3);
    this.river = add.tileSprite(0, 0, w, h, 'water').setOrigin(0).setDepth(-4);
    this.riverGlints = add.tileSprite(0, 0, w, h, 'ripples').setOrigin(0).setDepth(-3).setAlpha(0.75);
    if (scene.game.renderer.type === Phaser.WEBGL) {
      const mask = scene.make.image({ x: 0, y: 0, key: 'river-mask', add: false }).setOrigin(0).createBitmapMask();
      this.river.setMask(mask);
      this.riverGlints.setMask(mask);
    }
    this.ground = add.image(0, 0, 'ground').setOrigin(0).setDepth(-1);

    this.makeTextures();

    const giant = markers.find((m) => m.name === MARKER_GIANT);
    if (giant) {
      const footX = (giant.x ?? 0) + (giant.width ?? 0) / 2;
      const footY = (giant.y ?? 0) + (giant.height ?? 0);
      this.shadow(footX + 4, footY - 5, 128, 26);
      this.lantern = { x: footX - 1, y: footY - 22 };
      const tree = add
        .image(footX, footY, 'giant-tree')
        .setOrigin(GIANT.footX / GIANT.w, GIANT.footY / GIANT.h)
        // In front of the trunk's row, behind the row below it.
        .setDepth((giant.y ?? 0) + TILE / 2 - 0.2);
      const left = footX - GIANT.footX;
      const top = footY - GIANT.footY;
      this.talls.push({ sprite: tree, crown: new Phaser.Geom.Rectangle(left + 20, top, GIANT.w - 40, 135) });
    }

    const river = markers.find((m) => m.name === MARKER_RIVER);
    let at = 0;
    for (const p of river?.polyline ?? []) {
      const x = (river?.x ?? 0) + p.x;
      const y = (river?.y ?? 0) + p.y;
      const last = this.line[this.line.length - 1];
      if (last) at += Math.hypot(x - last.x, y - last.y);
      this.line.push({ x, y, at });
    }
    // The river is already flowing when the player arrives.
    for (let s = 0; s < at; s += 90) this.setAdrift(s);
  }

  /** A soft shadow on the ground, its centre at (x, y). */
  shadow(x: number, y: number, w: number, h: number): Phaser.GameObjects.Image {
    return this.scene.add.image(x, y, 'shadow').setDisplaySize(w, h).setDepth(-0.5).setAlpha(0.28);
  }

  /** Paint the ground for the season; its picture is only loaded when needed. */
  setSeason(season: string): void {
    const want = { Automne: 'ground-automne', Hiver: 'ground-hiver' }[season] ?? 'ground';
    if (want === this.look) return;
    this.look = want;
    if (this.scene.textures.exists(want)) {
      this.ground.setTexture(want);
      return;
    }
    this.scene.load.image(want, `tiles/${want}.png`);
    this.scene.load.once(`filecomplete-image-${want}`, () => {
      if (this.look === want) this.ground.setTexture(want);
    });
    this.scene.load.start();
  }

  update(time: number, delta: number): void {
    const t = time / 1000;
    this.river.tilePositionY -= delta * CURRENT;
    this.river.tilePositionX = Math.sin(t * 0.7) * 1.5;
    this.riverGlints.tilePositionY -= delta * CURRENT * 1.6;
    this.riverGlints.tilePositionX = Math.sin(t * 1.3 + 1) * 2;
    this.riverGlints.setAlpha(0.6 + 0.15 * Math.sin(t * 2.1));
    this.pond.tilePositionX = Math.sin(t * 0.25) * 3;
    this.pond.tilePositionY = Math.cos(t * 0.2) * 2;
    this.pondGlints.tilePositionX = t * 1.5;
    this.pondGlints.setAlpha(0.22 + 0.12 * Math.sin(t * 0.9));

    if (this.line.length < 2) return;
    const end = this.line[this.line.length - 1].at;
    if (time >= this.nextDrift) {
      this.setAdrift(0);
      this.nextDrift = time + DRIFT_EVERY * (0.6 + Math.random() * 0.8);
    }
    this.drifters = this.drifters.filter((d) => {
      d.s += d.speed * delta;
      if (d.s >= end) {
        d.obj.destroy();
        return false;
      }
      const p = this.pointAt(d.s);
      const wobble = Math.sin(t * 1.7 + d.phase) * 1.5;
      d.obj.setPosition(Math.round(p.x + p.nx * (d.side + wobble)), Math.round(p.y + p.ny * (d.side + wobble)));
      d.obj.rotation = Math.sin(t + d.phase) * 0.6;
      // Fade in at the source, out at the mouth.
      d.obj.alpha = Math.min(1, d.s / 40, (end - d.s) / 40) * (d.obj.getData('alpha') as number);
      return true;
    });
  }

  private setAdrift(s: number): void {
    const leaf = Math.random() < 0.45;
    const obj = this.scene.add
      .image(0, 0, leaf ? `leaf${Math.floor(Math.random() * 3)}` : 'foam')
      .setDepth(-0.9)
      .setData('alpha', leaf ? 1 : 0.7);
    this.drifters.push({
      obj,
      s,
      side: (Math.random() - 0.5) * 30,
      speed: CURRENT * (0.8 + Math.random() * 0.5) * (leaf ? 1 : 1.2),
      phase: Math.random() * 10,
    });
  }

  /** The point at distance s along the river, and the normal there. */
  private pointAt(s: number): { x: number; y: number; nx: number; ny: number } {
    let i = 1;
    while (i < this.line.length - 1 && this.line[i].at < s) i++;
    const a = this.line[i - 1];
    const b = this.line[i];
    const len = Math.max(1e-6, b.at - a.at);
    const k = Phaser.Math.Clamp((s - a.at) / len, 0, 1);
    const dx = (b.x - a.x) / len;
    const dy = (b.y - a.y) / len;
    return { x: a.x + (b.x - a.x) * k, y: a.y + (b.y - a.y) * k, nx: -dy, ny: dx };
  }

  private makeTextures(): void {
    const tex = this.scene.textures;
    if (!tex.exists('shadow')) {
      // A flat, cool ellipse.
      const g = this.scene.add.graphics();
      g.fillStyle(0x14204a, 1).fillEllipse(32, 12, 64, 24);
      g.generateTexture('shadow', 64, 24);
      g.destroy();
    }
    const leaves = [
      [0x8fae3a, 0x6f8f2a],
      [0xd9a53a, 0xb07a2a],
      [0xb8552e, 0x8a3a22],
    ];
    leaves.forEach(([light, dark], i) => {
      if (tex.exists(`leaf${i}`)) return;
      const g = this.scene.add.graphics();
      g.fillStyle(light).fillRect(0, 1, 3, 1).fillRect(1, 0, 2, 1);
      g.fillStyle(dark).fillRect(1, 2, 2, 1).fillRect(3, 1, 1, 1);
      g.generateTexture(`leaf${i}`, 4, 3);
      g.destroy();
    });
    if (!tex.exists('foam')) {
      const g = this.scene.add.graphics();
      g.fillStyle(0xe6f4fa).fillRect(0, 0, 3, 1).fillRect(4, 1, 2, 1);
      g.generateTexture('foam', 6, 2);
      g.destroy();
    }
  }
}
