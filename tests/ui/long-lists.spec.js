// A long Changes list: drawn ROWS_CHUNK rows at a time as it's scrolled;
// ticking All covers the rows not drawn yet; only a few new rows flash.
const { test, expect } = require("@playwright/test");
const { watchErrors, openWorkingCopy } = require("./helpers");

test("10,000 changes", async ({ page }) => {
  const noErrors = watchErrors(page);
  await openWorkingCopy(page);
  const ms = await page.evaluate(async () => {
    state.changes = Array.from({ length: 10000 }, (_, i) => ({ path: `gen/d${Math.floor(i / 100)}/f${i}.c`, item: "modified", props: "none", isDir: false }));
    const t = performance.now();
    renderChanges();
    await new Promise(r => requestAnimationFrame(() => setTimeout(r)));
    return performance.now() - t;
  });
  expect(ms).toBeLessThan(500); // was 1.4 s, drawing them all
  const rows = page.locator("#changes > tr");
  expect(await rows.count()).toBe(501); // the "Changes" heading, 499 files and "9,501 more…"
  await expect(page.locator("#changes tr.more")).toHaveText("9,501 more… Show all");
  await expect(page.locator("#changes tr.fresh")).toHaveCount(0); // thousands new: no flash
  await expect(page.locator("#changeCount")).toHaveText("10,000 of 10,000 ticked");

  // All ticks every one, drawn or not.
  await page.locator("#selAll").check();
  expect(await page.evaluate(() => checkedChanges().length)).toBe(10000);

  // Scrolling down draws more, 500 at a time.
  const steps = await page.evaluate(async () => {
    const s = $("changes").closest(".scroll");
    let i = 0;
    for (; i < 100 && $("changes").querySelector("tr.more"); i++) {
      s.scrollTop = s.scrollHeight;
      await new Promise(r => requestAnimationFrame(() => setTimeout(r, 20)));
    }
    return i;
  });
  expect(steps).toBeGreaterThanOrEqual(19);
  expect(await rows.count()).toBe(10001); // and the heading
  await expect(page.locator("#changes tr.more")).toHaveCount(0);
  await expect(page.locator("#changes > tr").last()).toContainText("gen/d99/f9999.c");
  await expect(page.locator("#changes > tr").last().locator("input")).toBeChecked();

  // Show all draws the rest at once.
  await page.evaluate(() => { $("changes").closest(".scroll").scrollTop = 0; renderChanges(); });
  await page.locator("#changes tr.more").getByRole("button", { name: "Show all" }).click();
  expect(await rows.count()).toBe(10001);

  // A few new files do flash.
  await page.evaluate(() => {
    state.changes = state.changes.slice(0, 20).concat([{ path: "gen/new1.c", item: "modified", props: "none", isDir: false }]);
    renderChanges();
  });
  await expect(page.locator("#changes tr.fresh")).toHaveCount(1);
  noErrors();
});
