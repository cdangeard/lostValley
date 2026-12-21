import Phaser from 'phaser';
import { BEASTS, HOUSES, PEOPLE, THINGS, TOOLS, TREES } from '../art';
import { loadScenery } from '../scenery';

/** Loads the shared assets (served from ../assets) before entering the valley. */
export class BootScene extends Phaser.Scene {
  constructor() {
    super('boot');
  }

  preload(): void {
    this.load.tilemapTiledJSON('valley', 'maps/valley.json');
    this.load.image('terrain', 'tiles/terrain.png');
    const sheet = (key: string, w: number, h: number) =>
      this.load.spritesheet(key, `sprites/${key}.png`, { frameWidth: w, frameHeight: h });
    sheet('people', PEOPLE.w, PEOPLE.h);
    sheet('beasts', BEASTS.w, BEASTS.h);
    sheet('things', THINGS.w, THINGS.h);
    sheet('buildings', HOUSES.w, HOUSES.h);
    sheet('trees', TREES.w, TREES.h);
    sheet('tools', TOOLS.size, TOOLS.size);
    loadScenery(this.load);
    this.load.json('contenu', 'data/contenu.json');
    this.load.json('constellation', 'data/constellation.json');
  }

  create(): void {
    this.scene.start('valley');
  }
}
