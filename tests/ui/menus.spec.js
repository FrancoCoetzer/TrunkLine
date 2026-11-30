// The right-click menus: a file in Changes, and a working copy in the
// sidebar (its ⋯ too). Remove lives there now, not in a corner.
const { test, expect } = require("@playwright/test");
const { watchErrors, openWorkingCopy, shot } = require("./helpers");

test("a file's menu: add a new file, then revert it", async ({ page }, info) => {
  const noErrors = watchErrors(page);
  await openWorkingCopy(page);
  const row = page.locator("#changes tr", { hasText: "docs/calibration.md" });
  await row.click({ button: "right" });
  const menu = page.locator("#fileMenu");
  await expect(menu).toBeVisible();
  await expect(page.locator("#diffTitle")).toHaveText("docs/calibration.md"); // a right-click picks the file
  await expect(menu.getByRole("menuitem", { name: "Add to svn" })).toBeVisible();
  await expect(menu.getByRole("menuitem", { name: "Revert…" })).toBeHidden(); // nothing to revert on a new file
  await shot(page, info, "file-menu");
  await menu.getByRole("menuitem", { name: "Add to svn" }).click();
  await expect(page.locator("#changes tr", { hasText: "docs/calibration.md" }).locator(".st")).toHaveText("A");

  // Revert from the menu asks first, and puts the file back to new.
  await page.locator("#changes tr", { hasText: "docs/calibration.md" }).click({ button: "right" });
  await expect(menu.getByRole("menuitem", { name: "Add to svn" })).toBeHidden();
  await menu.getByRole("menuitem", { name: "Revert…" }).click();
  await expect(page.locator("#confirmDlg")).toBeVisible();
  await page.locator("#confirmOk").click();
  await expect(page.locator("#changes tr", { hasText: "docs/calibration.md" }).locator(".st")).toHaveText("?");

  // The ⋯ above the diff opens the same menu; Esc closes it.
  await page.locator("#fileMenuBtn").click();
  await expect(menu).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(menu).toBeHidden();
  noErrors();
});

test("a working copy's menu in the sidebar: Remove asks first", async ({ page }, info) => {
  const noErrors = watchErrors(page);
  await openWorkingCopy(page);
  const item = page.locator("#wcList .navrow").first();
  await item.locator(".navitem").click({ button: "right" });
  const menu = page.locator("#wcItemMenu");
  await expect(menu).toBeVisible();
  await shot(page, info, "wc-menu");
  await menu.getByRole("menuitem", { name: "Remove from the list…" }).click();
  await expect(page.locator("#confirmDlg")).toBeVisible();
  await page.locator("#confirmDlg").getByRole("button", { name: "Cancel" }).click();
  await expect(page.locator("#wcList .navitem")).not.toHaveCount(0);
  await expect(page.locator("#wcView")).toBeVisible();

  // The ⋯ opens the same menu.
  await item.locator(".navmore").click();
  await expect(menu).toBeVisible();
  await page.keyboard.press("Escape");
  noErrors();
});
