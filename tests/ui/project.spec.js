// TortoiseSVN's project settings (bugtraq:*, tsvn:*): set on the fixture's
// working copy for this test only (as local property changes, which svn
// reads too) and reverted after.
const { execFileSync } = require("child_process");
const { test, expect } = require("@playwright/test");
const { fx, watchErrors, openWorkingCopy } = require("./helpers");

const svn = (...args) => execFileSync("svn", ["--non-interactive", ...args], { stdio: "pipe" });

test.afterEach(() => { svn("revert", "-q", "--depth", "empty", fx().wc); });

test("issue tracker, template, minimum length and width marker", async ({ page }) => {
  const noErrors = watchErrors(page);
  const { wc } = fx();
  for (const [k, v] of Object.entries({
    "bugtraq:url": "https://bugs.example.org/show/%BUGID%",
    "bugtraq:message": "Issue: %BUGID%",
    "bugtraq:logregex": "[Ii]ssue #?(\\d+)",
    "bugtraq:warnifnoissue": "yes",
    "tsvn:logtemplate": "Summary:\n",
    "tsvn:logminsize": "15",
    "tsvn:logwidthmarker": "72",
  })) svn("propset", "-q", k, v, wc);
  await openWorkingCopy(page);

  // The commit box: the template, the issue field, the marker.
  const msg = page.locator("#commitMsg");
  await expect(msg).toHaveValue("Summary:\n");
  await expect(page.locator("#issueRow")).toBeVisible();
  await expect(page.locator("#issueLabel")).toHaveText("Bug-ID / Issue-Nr:");
  await expect(msg).toHaveClass(/ruled/);

  // The template alone, or too short a message, isn't committed.
  await page.locator("#changes").getByText("src/motor.c").click();
  await page.locator("#commitBtn").click();
  await expect(page.locator(".toast").last()).toContainText("Write a commit message first");
  await msg.fill("Summary: x");
  await page.locator("#commitBtn").click();
  await expect(page.locator(".toast").last()).toContainText("at least 15 characters (this one has 10)");
  // Numbers only in the issue field.
  await msg.fill("Summary: encoder support");
  await page.locator("#issueId").fill("abc");
  await page.locator("#commitBtn").click();
  await expect(page.locator(".toast").last()).toContainText("numbers only");

  // The line the issue field adds (not committed: the fixture stays as it is).
  await page.locator("#issueId").fill("12 , 34");
  expect(await page.evaluate(() => withIssue("Fix it\n"))).toBe("Fix it\nIssue: 12,34");

  // Issue numbers in log messages: one regex, its groups the numbers.
  const refs = await page.evaluate(() => issueRefs("Fix issue #12, see Issue 7"));
  expect(refs.map(r => r.id)).toEqual(["12", "7"]);
  const links = await page.evaluate(() => withIssueLinks("Fix issue #12 now").map(n => typeof n === "string" ? n : "<" + n.textContent + ">").join(""));
  expect(links).toBe("Fix issue #<12> now");
  // Two regexes (find the mention, then the numbers), and none (bugtraq:message's text).
  expect(await page.evaluate(() => {
    state.project.issueRegex = ["[Ii]ssues?:?(\\s*(,|and)?\\s*#\\d+)+", "(\\d+)"];
    const two = issueRefs("Issues #3, #4 and #5; not #6").map(r => r.id);
    state.project.issueRegex = [];
    const none = issueRefs("Done.\nIssue: 8, 9").map(r => r.id);
    state.project.issueRegex = ["(unclosed"];
    const bad = issueRefs("Issue #1").length;
    return [two, none, bad];
  })).toEqual([["3", "4", "5"], ["8", "9"], 0]);
  noErrors();
});

test("no settings: nothing changes", async ({ page }) => {
  await openWorkingCopy(page);
  await expect(page.locator("#commitMsg")).toHaveValue("");
  await expect(page.locator("#issueRow")).toBeHidden();
  expect(await page.evaluate(() => withIssueLinks("issue #12").length)).toBe(1);
});
