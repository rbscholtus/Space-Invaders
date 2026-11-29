import { CDPSession, FileChooser, Page, expect } from "@playwright/test";

// The state the app publishes on the page (internal/app/game.go
// publishState).
export type AppState = {
  mode: "loading" | "roms" | "game";
  message: string;
  hiscore: number;
  shader: "crt" | "clean";
  held: string; // the controls held, as "left fire"
  coins: number; // coins inserted so far
  menu: "settings" | "about" | ""; // the settings card, when it shows
  lives: number; // the DIP switches
  bonus: 1000 | 1500;
  volume: number;
  paused: boolean; // by the player: P, or a tap on the picture
  picture: "game" | "roms" | "settings" | "about"; // what the picture shows
};

export async function appState(page: Page): Promise<AppState> {
  const json = await page.evaluate(() => (window as any).invadersState);
  return json ? JSON.parse(json) : { mode: "loading", message: "", hiscore: 0, shader: "crt", held: "", coins: 0, menu: "", lives: 3, bonus: 1500, volume: 50, paused: false, picture: "roms" };
}

// Where things are, in CSS pixels (internal/app/game.go publishLayout).
export type Box = { x: number; y: number; w: number; h: number };
export type AppLayout = {
  view: "cabinet" | "screen";
  chosen: "auto" | "cabinet" | "screen";
  tube: Box;
  cabinet: Box;
  frame: Box;
  art: boolean;
  zoom: number;
  touch: boolean;
  // Where to tap, by control id (left, fire, coin1, ...) or area (plate,
  // marquee).
  targets: Record<string, Box>;
};

export const middle = (b: Box) => ({ x: b.x + b.w / 2, y: b.y + b.h / 2 });

export async function appLayout(page: Page): Promise<AppLayout | undefined> {
  const json = await page.evaluate(() => (window as any).invadersLayout);
  return json ? JSON.parse(json) : undefined;
}

// Waits until the loader has started the app.
export async function waitForApp(page: Page) {
  await page.waitForFunction(() => (window as any).invadersTimings !== undefined, null, { timeout: 90_000 });
  await expect(page.locator("#loader")).toBeHidden();
}

// Holds a key long enough for Ebitengine, which reads the keyboard once per
// frame, to see it.
export async function pressKey(page: Page, key: string) {
  await page.keyboard.down(key);
  await page.waitForTimeout(200);
  await page.keyboard.up(key);
}

// Presses O until the app opens the file chooser. Ebitengine reads the
// keyboard once per frame, and with software rendering in CI a frame can
// be late, so the key is held until the chooser opens, and pressed again if
// it hasn't opened after 5 s (about how long a key press lets a page open a
// chooser).
export async function openFileChooser(page: Page): Promise<FileChooser> {
  for (let attempt = 1; ; attempt++) {
    const next = page.waitForEvent("filechooser", { timeout: 5_000 });
    await page.keyboard.down("o");
    try {
      return await next;
    } catch (e) {
      if (attempt === 5) throw e;
    } finally {
      await page.keyboard.up("o");
    }
  }
}

// Ebitengine reads the mouse and touches once per frame, so presses last a
// few frames.
export async function mouseDown(page: Page, x: number, y: number) {
  await page.mouse.move(x, y);
  await page.mouse.down();
}

export async function doubleClick(page: Page, x: number, y: number) {
  await page.mouse.move(x, y);
  for (let i = 0; i < 2; i++) {
    await page.mouse.down();
    await page.waitForTimeout(60);
    await page.mouse.up();
    await page.waitForTimeout(60);
  }
}

// Touches go through the DevTools protocol, as real touch events.
const sessions = new WeakMap<Page, CDPSession>();

export async function touch(page: Page, points: { x: number; y: number }[]) {
  let cdp = sessions.get(page);
  if (!cdp) {
    cdp = await page.context().newCDPSession(page);
    sessions.set(page, cdp);
  }
  await cdp.send("Input.dispatchTouchEvent", { type: points.length ? "touchStart" : "touchEnd", touchPoints: points });
}

export async function doubleTap(page: Page, x: number, y: number) {
  for (let i = 0; i < 2; i++) {
    await touch(page, [{ x, y }]);
    await page.waitForTimeout(60);
    await touch(page, []);
    await page.waitForTimeout(60);
  }
}

// The middle of a character cell of the picture (28 × 32 cells of 8 × 8
// pixels on the 224 × 256 monitor), in CSS pixels: where to tap the
// settings card's rows.
export function cell(tube: Box, col: number, row: number) {
  return { x: tube.x + ((col * 8 + 4) / 224) * tube.w, y: tube.y + ((row * 8 + 4) / 256) * tube.h };
}
