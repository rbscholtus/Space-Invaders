import { test, expect } from "@playwright/test";
import { appLayout, appState, doubleClick, middle, pressKey, waitForApp } from "./app";

// The settings card (DESIGN §13.1). The app publishes what it shows and
// the settings, so the tests need no ROMs.

test("S opens the settings; a change is applied and remembered", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appState(page)).mode, { intervals: [300] }).toBe("roms");
  await page.mouse.click(10, 10); // focus the page

  await pressKey(page, "s");
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("settings");

  await pressKey(page, "ArrowRight"); // LIVES: 3 → 4
  await expect.poll(async () => (await appState(page)).lives, { intervals: [100] }).toBe(4);

  await pressKey(page, "Escape");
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
  await pressKey(page, "Enter");
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("about");
});
