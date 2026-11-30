// The revision graph's drawing: gap rows for commits Go left out, and
// lanes whose lives don't overlap sharing a column.
const { test, expect } = require("@playwright/test");
const { watchErrors, openWorkingCopy } = require("./helpers");

test("gaps, and a column shared by a deleted branch and a later one", async ({ page }) => {
  const noErrors = watchErrors(page);
  await openWorkingCopy(page);
  const lane = (name, from, to, parent, parentRev) => ({ kind: name === "trunk" ? "trunk" : "branch", name, path: "/" + name, from, to, parent, parentRev });
  const c = (rev, lane, extra) => ({ rev, lane, author: "ann", date: "2026-01-01T00:00:00Z", message: "r" + rev, ...extra });
  const g = {
    lanes: [lane("trunk", 1, 0, -1, 0), lane("old", 3, 5, 0, 2), lane("new", 20, 0, 0, 19)],
    // Newest first: "new" (r20-21), trunk r19, 13 commits left out, "old" (r3-5, deleted in r5), trunk r1-2.
    commits: [c(21, 2), c(20, 2), c(19, 0), { rev: 18, oldest: 6, lane: -1, skipped: 13 }, c(5, 1), c(4, 1), c(3, 1), c(2, 0), c(1, 0)],
    merges: [],
  };
  const drawn = await page.evaluate(g => {
    ask($("graphDlg")); // open, as openGraph does
    renderGraph(g);
    const svg = document.querySelector("#graphBody svg");
    return { width: svg.getAttribute("width"), cx: [...svg.querySelectorAll("circle")].map(e => e.getAttribute("cx")) };
  }, g);
  expect(drawn.width).toBe(String(24 + 2 * 18)); // two columns, not three
  // Circles (gap rows have none): new r21, new r20, trunk, old r5, old r4, old r3, trunk, trunk.
  expect(drawn.cx).toEqual(["30", "30", "12", "30", "30", "30", "12", "12"]);
  await expect(page.locator("#graphStats")).toHaveText("21 commits (8 shown) · 3 lanes · 0 merges");
  const gap = page.locator("#graphBody .row.gap");
  await expect(gap).toHaveText("⋯ 13 commits, r6–r18");
  await gap.click();
  await expect(page.locator("#graphDetail")).toContainText("13 commits not drawn");
  noErrors();
});
