import { test, expect, Page } from "@playwright/test";
import { appLayout, appState, doubleClick, middle, mouseDown, pressKey, waitForApp } from "./app";

// The cabinet's controls with the mouse, and zooming (DESIGN §11.1, §13).
// No ROMs in CI: the app publishes the controls held and the coins
// inserted, which it reads whether or not a game runs.

async function cabinet(page: Page) {
  await page.goto("/");
  await waitForApp(page);
  // Wait for the art: decoding and uploading it makes a few frames slow,
  // and a press shorter than a frame goes unseen.
  await expect.poll(async () => (await appLayout(page))?.art, { intervals: [300] }).toBe(true);
  await page.waitForTimeout(500);
  return (await appLayout(page))!;
}

test("holding the mouse on a button holds it", async ({ page }) => {
  const lay = await cabinet(page);
  const fire = middle(lay.targets.fire);

  await mouseDown(page, fire.x, fire.y);
  await expect.poll(async () => (await appState(page)).held, { intervals: [100] }).toBe("fire");
  await page.mouse.up();
  await expect.poll(async () => (await appState(page)).held, { intervals: [100] }).toBe("");
});

test("a click on the instruction plate inserts a coin, every click", async ({ page }) => {
  const lay = await cabinet(page);
  const plate = middle(lay.targets.plate);

  await mouseDown(page, plate.x, plate.y);
  await page.waitForTimeout(60);
  await page.mouse.up();
  await expect.poll(async () => (await appState(page)).coins, { intervals: [100] }).toBe(1);

  await doubleClick(page, plate.x, plate.y);
  await expect.poll(async () => (await appState(page)).coins, { intervals: [100] }).toBe(3);
});

test("Ctrl with + and − zooms, and a double-click goes back to the frame", async ({ page }) => {
  await cabinet(page);
  await page.mouse.click(10, 10); // focus the page

  await page.keyboard.down("Control");
  await pressKey(page, "Equal");
  await pressKey(page, "Equal");
  await page.keyboard.up("Control");
  await expect.poll(async () => (await appLayout(page))?.zoom, { intervals: [100] }).toBe(0.5);
  const tube = (await appLayout(page))!.tube;

  // Zoomed in, the picture is bigger.
  await page.mouse.move(450, 350);
  await page.keyboard.down("Control");
  await page.mouse.wheel(0, -100);
  await page.keyboard.up("Control");
  await expect.poll(async () => (await appLayout(page))!.tube.h, { intervals: [100] }).toBeGreaterThan(tube.h);

  // A double-click on the cabinet, away from the controls, resets it.
  await doubleClick(page, 10, 10);
  await expect.poll(async () => (await appLayout(page))?.zoom, { intervals: [100] }).toBe(0);
});

test("on the ROM screen a click on the picture opens the file picker, and doesn't pause; P does", async ({ page }) => {
  const lay = await cabinet(page);
  const tube = middle(lay.tube);

  const chooser = page.waitForEvent("filechooser", { timeout: 5_000 });
  await mouseDown(page, tube.x, tube.y);
  await page.waitForTimeout(60);
  await page.mouse.up();
  await chooser;
  expect((await appState(page)).paused).toBe(false);

  await pressKey(page, "p");
  await expect.poll(async () => (await appState(page)).paused, { intervals: [100] }).toBe(true);
  await pressKey(page, "p");
  await expect.poll(async () => (await appState(page)).paused, { intervals: [100] }).toBe(false);
});
