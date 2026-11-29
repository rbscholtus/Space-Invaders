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

test("a tap on the instruction plate inserts a coin, every tap", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.art, { intervals: [300] }).toBe(true); // frames are slow while it loads
  await page.waitForTimeout(500);
  const plate = middle((await appLayout(page))!.targets.plate);

  for (const want of [1, 2]) {
    await touch(page, [plate]);
    await page.waitForTimeout(100);
    await touch(page, []);
    await expect.poll(async () => (await appState(page)).coins, { intervals: [100] }).toBe(want);
  }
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

  // It accepts no pictures, so phones open the file browser, not the camera.
  expect(await input.getAttribute("accept")).not.toMatch(/image|video|\*\/\*/);
  const box = (await input.boundingBox())!;
  const tube = (await appLayout(page))!.tube;
  expect(Math.abs(box.y - tube.y)).toBeLessThanOrEqual(1);
  expect(Math.abs(box.height - tube.h)).toBeLessThanOrEqual(1);

  await input.setInputFiles({ name: "holiday.jpg", mimeType: "image/jpeg", buffer: Buffer.from("not a rom") });
  await expect
    .poll(async () => (await appState(page)).message, { intervals: [300] })
    .toBe("These aren't the invaders ROMs. Found: holiday.jpg");
});

test("the settings card shows in the screen view, and the touch buttons work it", async ({ page }) => {
  await page.goto("/");
  await waitForApp(page);
  await expect.poll(async () => (await appLayout(page))?.art, { intervals: [300] }).toBe(true);
  await page.waitForTimeout(500); // frames are slow while the art loads

  const marquee = middle((await appLayout(page))!.targets.marquee);
  await doubleTap(page, marquee.x, marquee.y);
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("settings");

  // The card shows in the screen view, with < > and NEXT only.
  await expect.poll(async () => (await appLayout(page))?.view, { intervals: [100] }).toBe("screen");
  const lay = (await appLayout(page))!;
  expect(lay.chosen).toBe("auto");
  expect(Object.keys(lay.targets).sort()).toEqual(["fire", "left", "right"]);

  const press = async (p: { x: number; y: number }) => {
    await touch(page, [p]);
    await page.waitForTimeout(150);
    await touch(page, []);
    await page.waitForTimeout(150);
  };

  // > on LIVES; NEXT, then > on BONUS LIFE AT.
  await press(middle(lay.targets.right));
  await expect.poll(async () => (await appState(page)).lives, { intervals: [100] }).toBe(4);
  await press(middle(lay.targets.fire));
  await press(middle(lay.targets.right));
  await expect.poll(async () => (await appState(page)).bonus, { intervals: [100] }).toBe(1000);

  // A tap on the card's own ">" still works: LIVES is row 9, ">" column 26.
  await press(cell(lay.tube, 26, 9));
  await expect.poll(async () => (await appState(page)).lives, { intervals: [100] }).toBe(5);

  // The buttons alone reach About and Close: NEXT five times from LIVES is
  // ABOUT, > opens it, NEXT goes back, NEXT again is CLOSE, and > closes,
  // back to the view chosen.
  for (let i = 0; i < 5; i++) await press(middle(lay.targets.fire));
  await press(middle(lay.targets.right));
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("about");
  await press(middle(lay.targets.fire));
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("settings");
  await press(middle(lay.targets.fire));

  // The finger on > that closes it, held on, doesn't become a held >
  // (Right) in the game: it started on the card.
  await touch(page, [middle(lay.targets.right)]);
  await expect.poll(async () => (await appState(page)).menu, { intervals: [100] }).toBe("");
  await page.waitForTimeout(300);
  expect((await appState(page)).held).toBe("");
  await touch(page, []);
  await expect.poll(async () => (await appLayout(page))?.view, { intervals: [100] }).toBe("cabinet");
});
