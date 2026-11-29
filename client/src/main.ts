import '@fontsource/jersey-10/latin-400.css';
import '@fontsource/alegreya/latin-400.css';
import '@fontsource/alegreya/latin-700.css';
import '@fontsource/alegreya/latin-400-italic.css';
import Phaser from 'phaser';
import { BootScene } from './scenes/BootScene';
import { ValleyScene } from './scenes/ValleyScene';

/** Names over heads use the HUD's pixel font: wait for it before drawing text. */
async function start(): Promise<void> {
  try {
    await Promise.race([document.fonts.load('16px "Jersey 10"'), new Promise((r) => setTimeout(r, 1500))]);
  } catch {
    // Text falls back to the system font.
  }
  const game = new Phaser.Game({
    type: Phaser.AUTO,
    parent: 'game',
    backgroundColor: '#1d2b1f',
    pixelArt: true,
    roundPixels: true,
    scale: { mode: Phaser.Scale.RESIZE, width: '100%', height: '100%' },
    scene: [BootScene, ValleyScene],
  });
  // In development, tests and screenshot scripts can reach the game.
  if (import.meta.env.DEV) (window as unknown as { lv: Phaser.Game }).lv = game;
}

void start();
