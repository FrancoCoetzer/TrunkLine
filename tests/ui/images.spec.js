// Image diffs: a changed picture shows as pictures in Changes and Compare,
// in each mode, in the light and the dark theme.
const { test, expect } = require("@playwright/test");
const { watchErrors, openWorkingCopy, shot } = require("./helpers");

for (const theme of ["light", "dark"]) {
  test.describe(theme, () => {
    let noErrors;
    test.beforeEach(async ({ page }) => {
      noErrors = watchErrors(page);
      await openWorkingCopy(page, theme);
      await page.evaluate(() => localStorage.removeItem("imgMode"));
    });
    test.afterEach(() => noErrors());

    test("a changed picture, in each mode", async ({ page }, info) => {
      await page.locator("#changes").getByText("art/logo.bmp").click();
      const view = page.locator("#diff .imgdiff");
      await expect(view).toContainText("Before 120×80");
      await expect(view).toContainText("after 120×80");
      await expect(view.locator(".imgsbs img")).toHaveCount(2);
      await shot(page, info, theme + "-image-side-by-side");
      await view.getByRole("button", { name: "Swipe" }).click();
      await expect(view.getByRole("slider", { name: /Swipe/ })).toBeVisible();
      await shot(page, info, theme + "-image-swipe");
      await view.getByRole("button", { name: "Onion skin" }).click();
      await view.getByRole("slider").fill("80");
      await expect(view.locator(".imgstack img").nth(1)).toHaveCSS("opacity", "0.8");
      await view.getByRole("button", { name: "Difference" }).click();
      const note = view.locator("[data-changed]");
      await expect(note).toContainText("pixels differ");
      expect(Number(await note.getAttribute("data-changed"))).toBeGreaterThan(1000);
      await shot(page, info, theme + "-image-difference");
      // The mode is remembered for the next picture.
      expect(await page.evaluate(() => localStorage.getItem("imgMode"))).toBe("diff");
    });

    test("a new picture shows on its own", async ({ page }) => {
      await page.locator("#changes").getByText("art/new.bmp").click();
      await expect(page.locator("#diff .imgdiff")).toContainText("New picture: 40×40");
      await expect(page.locator("#diff .imgdiff img")).toHaveCount(1);
    });

    test("an SVG has its text diff too", async ({ page }) => {
      await page.locator("#changes").getByText("art/icon.svg").click();
      await expect(page.locator("#diff .imgdiff")).toContainText("Before 64×64");
      await page.locator("#diff").getByRole("button", { name: "Text diff" }).click();
      await expect(page.locator("#diff")).toContainText('fill="#3080e0"');
    });

    test("compare shows a picture at each side's revision", async ({ page }, info) => {
      await page.evaluate(() => {
        const root = state.view.info ? state.view.info.repoRoot : null;
        const base = (root || state.wcs[0].repoRoot);
        return showCompare({ url: base + "/branches/encoder", rev: 0, label: "encoder" }, { url: base + "/trunk", rev: 0, label: "trunk" });
      });
      await page.locator("#compareList").getByText("art/logo.bmp").click();
      const view = page.locator("#compareDiff .imgdiff");
      await expect(view).toContainText("Before 120×80");
      await view.getByRole("button", { name: "Difference" }).click();
      await expect(view.locator("[data-changed]")).toContainText("pixels differ");
      await shot(page, info, theme + "-image-compare");
    });

    test("history shows a picture before and after a revision", async ({ page }, info) => {
      await page.getByRole("tab", { name: "History" }).click();
      await page.locator("#log").getByText("Move the logo's box").click();
      await page.locator("#revDetail .paths").getByText("art/logo.bmp").click();
      const view = page.locator("#revDiff .imgdiff");
      await expect(view).toContainText("Before 120×80");
      await view.getByRole("button", { name: "Difference" }).click();
      await expect(view.locator("[data-changed]")).toContainText("pixels differ");
      await shot(page, info, theme + "-image-history");
    });

    test("history: a renamed picture, then a deleted one", async ({ page }) => {
      await page.evaluate(() => {
        state.historyFile = { url: state.info.repoRoot + "/old-art", label: "old-art" };
        state.log = [];
        setTab("history");
        return loadLog(true);
      });
      await page.locator("#log").getByText("Rename the logo to brand").click();
      await page.locator("#revDetail .paths").getByText("art/brand.bmp").click();
      // Before: the logo it was copied from; after: the renamed one, changed.
      const view = page.locator("#revDiff .imgdiff");
      await expect(view).toContainText("Before 120×80");
      await view.getByRole("button", { name: "Difference" }).click();
      expect(Number(await view.locator("[data-changed]").getAttribute("data-changed"))).toBeGreaterThan(1000);
      await page.locator("#log").getByText("Drop the brand picture").click();
      await page.locator("#revDetail .paths").getByText("art/brand.bmp").click();
      await expect(page.locator("#revDiff .imgdiff")).toContainText(/Deleted picture|deleted/i);
      await expect(page.locator("#revDiff .imgdiff img")).toHaveCount(1);
    });

    test("history: a picture a revision added, then a text file", async ({ page }) => {
      await page.getByRole("tab", { name: "History" }).click();
      await page.locator("#log").getByText("Motor driver: first version").click();
      const paths = page.locator("#revDetail .paths");
      await paths.getByText("art/logo.bmp").click();
      await expect(page.locator("#revDiff .imgdiff")).toContainText("New picture: 120×80");
      await paths.getByText("art/icon.svg").click();
      await page.locator("#revDiff").getByRole("button", { name: "Text diff" }).click();
      await expect(page.locator("#revDiff")).toContainText('fill="#e0a030"');
      await paths.getByText(/\.c$/).first().click();
      await expect(page.locator("#revDiff .imgdiff")).toHaveCount(0);
      await expect(page.locator("#revDiff .add").first()).toBeVisible();
    });
  });
}
