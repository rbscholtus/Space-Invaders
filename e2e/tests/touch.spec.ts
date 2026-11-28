import { test, expect } from "@playwright/test";
import { appLayout, appState, cell, doubleTap, middle, touch, waitForApp } from "./app";

// A phone held upright (the "phone" project): the cabinet's buttons are
// the controls, and the screen view has touch buttons (DESIGN §11.1, §13).

test("a finger on a cabinet button holds it, and two at once both count", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.touch, { intervals: [300] }).toBe(true);
  const lay = (await appLayout(page))!;
  expect(lay.view).toBe("cabinet");

  const left = middle(lay.targets.left);
  const fire = middle(lay.targets.fire);

  await touch(page, [left, fire]);
  await expect.poll(async () => (await appState(page)).held, { intervals: [100] }).toBe("left fire");
  await touch(page, []);
  await expect.poll(async () => (await appState(page)).held, { intervals: [100] }).toBe("");
});

test("a double tap on the instruction plate inserts a coin", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.art, { intervals: [300] }).toBe(true); // frames are slow while it loads
  await page.waitForTimeout(500);
  const plate = middle((await appLayout(page))!.targets.plate);

  await doubleTap(page, plate.x, plate.y);
  await expect.poll(async () => (await appState(page)).coins, { intervals: [100] }).toBe(1);
});

test("the screen view has touch buttons", async ({ page }) => {
  await page.goto("/?view=screen");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.targets.coin1, { intervals: [300] }).toBeDefined();
  const lay = (await appLayout(page))!;

  // The picture is above the buttons.
  expect(lay.targets.fire.y).toBeGreaterThanOrEqual(lay.tube.y + lay.tube.h);

  const coin = middle(lay.targets.coin1);
  await touch(page, [coin]);
  await page.waitForTimeout(150);
  await touch(page, []);
  await expect.poll(async () => (await appState(page)).coins, { intervals: [100] }).toBe(1);
});

test("on the ROM screen, a tap on the picture opens the file picker", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appState(page)).mode, { intervals: [300] }).toBe("roms");

  // A transparent file input lies over the picture, so the tap itself
  // opens the picker, as phones require.
  const input = page.locator('input[type="file"]');
  await expect(input).toBeAttached();
  const box = (await input.boundingBox())!;
  const tube = (await appLayout(page))!.tube;
  expect(Math.abs(box.y - tube.y)).toBeLessThanOrEqual(1);
  expect(Math.abs(box.height - tube.h)).toBeLessThanOrEqual(1);

  await input.setInputFiles({ name: "holiday.jpg", mimeType: "image/jpeg", buffer: Buffer.from("not a rom") });
  await expect
    .poll(async () => (await appState(page)).message, { intervals: [300] })
    .toBe("These aren't the invaders ROMs. Found: holiday.jpg");
});

test("a double tap on the marquee opens the settings, and a tap on > changes the lives", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.art, { intervals: [300] }).toBe(true);
  await page.waitForTimeout(500); // frames are slow while the art loads

  const lay = (await appLayout(page))!;
  const marquee = middle(lay.targets.marquee);
  await doubleTap(page, marquee.x, marquee.y);
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("settings");

  // LIVES is on row 9; its ">" is in column 26.
  const more = cell(lay.tube, 26, 9);
  await touch(page, [more]);
  await page.waitForTimeout(150);
  await touch(page, []);
  await expect.poll(async () => (await appState(page)).lives, { intervals: [100] }).toBe(4);
});
