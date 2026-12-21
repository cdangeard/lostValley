/** The first steps of a new player: one short tip at a time, gone once done. */
export type GuideStep = 'marcher' | 'agir' | 'choisir' | 'carnet';

const STEPS: { id: GuideStep; keys: string; touch: string }[] = [
  {
    id: 'marcher',
    keys: '<kbd>Z</kbd><kbd>Q</kbd><kbd>S</kbd><kbd>D</kbd>, les flèches ou un clic : marcher',
    touch: 'Touche une case pour y marcher',
  },
  {
    id: 'agir',
    keys: '<kbd>E</kbd> : utiliser l’outil en main sur la case devant toi',
    touch: 'Touche une case voisine pour y utiliser l’outil en main',
  },
  {
    id: 'choisir',
    keys: '<kbd>1</kbd> à <kbd>9</kbd> ou la molette : changer d’outil',
    touch: 'Touche la barre du bas pour changer d’outil',
  },
  {
    id: 'carnet',
    keys: '<kbd>Tab</kbd> : ouvrir ton carnet (sac, construction, talents…)',
    touch: 'Le carnet, en haut à droite : sac, construction, talents…',
  },
];

export class Guide {
  private left: GuideStep[];

  constructor(done: string[] = []) {
    this.left = STEPS.map((s) => s.id).filter((id) => !done.includes(id));
  }

  /** The tip to show now, as HTML, or '' when the player knows it all. */
  tip(touch: boolean): string {
    const step = STEPS.find((s) => s.id === this.left[0]);
    return step ? (touch ? step.touch : step.keys) : '';
  }

  /** The player just did this. Returns whether it was still to learn. */
  did(id: GuideStep): boolean {
    if (!this.left.includes(id)) return false;
    this.left = this.left.filter((s) => s !== id);
    return true;
  }

  finish(): void {
    this.left = [];
  }

  restart(): void {
    this.left = STEPS.map((s) => s.id);
  }

  get done(): GuideStep[] {
    return STEPS.map((s) => s.id).filter((id) => !this.left.includes(id));
  }
}
