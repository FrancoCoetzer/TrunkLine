// Blame while svn works on it: a moving bar and the time so far; closing the
// window stops it.
const { test, expect } = require("@playwright/test");
const { watchErrors, openWorkingCopy } = require("./helpers");

test("a slow blame shows it's working, and closing stops it", async ({ page }) => {
  const noErrors = watchErrors(page);
  await openWorkingCopy(page);
  // A blame that takes 2.5 s (svn on a long history) and is then thrown away.
  await page.evaluate(() => { openBlame(() => new Promise(r => setTimeout(() => r({ title: "^/trunk/x.c", repoRoot: "", lines: [] }), 2500))); });
  await expect(page.locator("#blameBar")).toHaveClass(/on/);
  await expect(page.locator("#blameCommit")).toContainText("Working out who last changed each line");
  await expect(page.locator("#blameCommit")).toContainText(/\d s\n.*Close to stop/s, { timeout: 4000 });
  await page.locator("#blameDlg").getByRole("button", { name: "Close" }).click();
  await expect(page.locator("#blameDlg")).not.toBeVisible();
  await expect(page.locator("#blameBar")).not.toHaveClass(/on/);
  await page.waitForTimeout(1000); // the load ends after the close: nothing shows
  await expect(page.locator("#blameDlg")).not.toBeVisible();

  // A real blame still works afterwards.
  await page.evaluate(() => openBlame(() => call("BlameFile", state.view.path, "src/motor.c")));
  await expect(page.locator("#blameStats")).toContainText("lines");
  await expect(page.locator("#blameBar")).not.toHaveClass(/on/);
  noErrors();
});
