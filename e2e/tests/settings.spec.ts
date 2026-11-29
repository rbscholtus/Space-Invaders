import { test, expect } from "@playwright/test";
import { appLayout, appState, cell, doubleClick, middle, mouseDown, pressKey, waitForApp } from "./app";

// The settings card (DESIGN §13.1). The app publishes what it shows and
// the settings, so the tests need no ROMs.

test("Tab opens and closes the settings; a change is applied and remembered", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appState(page)).mode, { intervals: [300] }).toBe("roms");
  await page.mouse.click(10, 10); // focus the page

  await pressKey(page, "Tab");
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("settings");

  await pressKey(page, "ArrowRight"); // LIVES: 3 → 4
  await expect.poll(async () => (await appState(page)).lives, { intervals: [100] }).toBe(4);

  // Enter and Esc do nothing on the card.
  await pressKey(page, "Enter");
  await pressKey(page, "Escape");
  await page.waitForTimeout(200);
  expect((await appState(page)).menu).toBe("settings");
  expect((await appState(page)).lives).toBe(4);

  await pressKey(page, "Tab");
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("");

  await page.reload();
  await waitForApp(page);
  await expect.poll(async () => (await appState(page)).lives, { intervals: [300] }).toBe(4);
});

test("?lives= and ?bonus1000 set the DIP switches", async ({ page }) => {
  await page.goto("/?lives=5&bonus1000");
  await waitForApp(page);
  await expect.poll(async () => (await appState(page)).lives, { intervals: [300] }).toBe(5);
  expect((await appState(page)).bonus).toBe(1000);
});

test("a double-click on the marquee opens the settings, and About", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.art, { intervals: [300] }).toBe(true);
  await page.waitForTimeout(500); // frames are slow while the art loads

  const marquee = middle((await appLayout(page))!.targets.marquee);
  await doubleClick(page, marquee.x, marquee.y);
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("settings");

  await pressKey(page, "ArrowUp"); // round to CLOSE
  await pressKey(page, "ArrowUp"); // ABOUT
  await pressKey(page, "ArrowRight"); // > on ABOUT opens it
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("about");
});

// A press belongs to the mode it started in (DESIGN §13): what closes the
// card doesn't then act in the game.

test("paused, the card opens and closes back to the pause, and the click on CLOSE does nothing more", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.art, { intervals: [300] }).toBe(true);
  await page.waitForTimeout(500); // frames are slow while the art loads
  await page.mouse.click(10, 10); // focus the page

  await pressKey(page, "p");
  await expect.poll(async () => (await appState(page)).paused, { intervals: [100] }).toBe(true);
  await pressKey(page, "Tab");
  await expect.poll(async () => (await appState(page)).picture, { intervals: [100] }).toBe("settings");

  // CLOSE is row 21. The click lifts on the picture, where a click would
  // resume: it doesn't, as it started on the card.
  const close = cell((await appLayout(page))!.tube, 5, 21);
  await mouseDown(page, close.x, close.y);
  await page.waitForTimeout(60);
  await page.mouse.up();
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("");
  await page.waitForTimeout(300);

  const state = await appState(page);
  expect(state.paused).toBe(true);
  expect(state.picture).toBe("roms"); // the card no longer shows
});

test("Space goes down the card; held as Tab closes it, it doesn't fire", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appState(page)).mode, { intervals: [300] }).toBe("roms");
  await page.mouse.click(10, 10); // focus the page

  await pressKey(page, "Tab");
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("settings");

  // Space goes from LIVES to BONUS LIFE AT, which > then changes.
  await pressKey(page, " ");
  await pressKey(page, "ArrowRight");
  await expect.poll(async () => (await appState(page)).bonus, { intervals: [100] }).toBe(1000);
  expect((await appState(page)).lives).toBe(3);

  await page.keyboard.down(" ");
  await page.waitForTimeout(200);
  await pressKey(page, "Tab");
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("");
  await page.waitForTimeout(300);
  expect((await appState(page)).held).toBe("");
  await page.keyboard.up(" ");
  await page.waitForTimeout(200); // a frame or more with it released

  // Pressed again, it fires.
  await page.keyboard.down(" ");
  await expect.poll(async () => (await appState(page)).held, { intervals: [100] }).toBe("fire");
  await page.keyboard.up(" ");
});
