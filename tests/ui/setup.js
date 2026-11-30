// Global setup: a throwaway repository and working copy, a scratch settings
// folder, and the debug build serving the page on :34115.
//
// The repository: trunk with a branch (encoder) and a tag (v1.0), three
// commits, a file that needs a lock, and local changes (a modified file and
// a new one).
const fs = require("fs");
const os = require("os");
const path = require("path");
const http = require("http");
const { execFileSync, spawn } = require("child_process");

const root = path.resolve(__dirname, "../..");
const bin = path.join(root, "build/bin/trunkline-dev");
const state = path.join(__dirname, ".fixture.json");

const run = (cmd, args, cwd) => execFileSync(cmd, args, { cwd, stdio: "pipe" });
const svn = (args, cwd) => run("svn", ["--non-interactive", ...args], cwd);
const write = (file, text) => { fs.mkdirSync(path.dirname(file), { recursive: true }); fs.writeFileSync(file, text); };

// bmp is a 24-bit BMP of w×h pixels, colour(x, y) giving [r, g, b]: a
// picture for the image diffs that needs no image library.
function bmp(w, h, colour) {
  const row = Math.ceil((w * 3) / 4) * 4, size = 54 + row * h;
  const b = Buffer.alloc(size);
  b.write("BM", 0);
  b.writeUInt32LE(size, 2);
  b.writeUInt32LE(54, 10);
  b.writeUInt32LE(40, 14);
  b.writeInt32LE(w, 18);
  b.writeInt32LE(h, 22);
  b.writeUInt16LE(1, 26);
  b.writeUInt16LE(24, 28);
  b.writeUInt32LE(row * h, 34);
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      const [r, g, bl] = colour(x, h - 1 - y); // rows are stored bottom up
      const o = 54 + y * row + x * 3;
      b[o] = bl;
      b[o + 1] = g;
      b[o + 2] = r;
    }
  }
  return b;
}
const inBox = (x, y, x0, y0, x1, y1) => x >= x0 && x < x1 && y >= y0 && y < y1;
// The logo, three times: committed, changed in a later commit, changed locally.
const logo = n => bmp(120, 80, (x, y) =>
  inBox(x, y, 16 + n * 20, 16, 56 + n * 20, 56) ? [255, 255, 255] : n === 2 && inBox(x, y, 84, 44, 112, 72) ? [80, 200, 120] : [40, 80, 200]);
const icon = fill => `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><circle cx="32" cy="32" r="24" fill="${fill}"/></svg>\n`;

function fixture(dir) {
  const repo = path.join(dir, "repo");
  const url = "file://" + repo;
  const wc = path.join(dir, "wc");
  run("svnadmin", ["create", repo]);
  svn(["mkdir", "--parents", "-m", "Project layout", url + "/trunk", url + "/branches", url + "/tags"]);
  svn(["checkout", "-q", url + "/trunk", wc]);
  write(path.join(wc, "src/motor.c"), "#include \"motor.h\"\n\nvoid motor_init(void) {\n  pwm_setup(20000);\n}\n");
  write(path.join(wc, "docs/readme.md"), "# Motor\n\nDriver for the main motor.\n");
  write(path.join(wc, "cad/housing.step"), "ISO-10303-21;\n");
  write(path.join(wc, "art/logo.bmp"), logo(0));
  write(path.join(wc, "art/icon.svg"), icon("#e0a030"));
  svn(["add", "-q", "src", "docs", "cad", "art"], wc);
  svn(["propset", "-q", "svn:needs-lock", "*", "cad/housing.step"], wc);
  svn(["commit", "-q", "-m", "Motor driver: first version"], wc);
  svn(["copy", "-m", "v1.0", url + "/trunk", url + "/tags/v1.0"]);
  svn(["copy", "-m", "Branch for the new encoder", url + "/trunk", url + "/branches/encoder"]);
  write(path.join(wc, "src/motor.c"), "#include \"motor.h\"\n\nvoid motor_init(void) {\n  pwm_setup(25000);\n}\n");
  svn(["commit", "-q", "-m", "Limit the speed; faster PWM"], wc);
  write(path.join(wc, "art/logo.bmp"), logo(1)); // trunk only: Compare with the branch shows it
  svn(["commit", "-q", "-m", "Move the logo's box"], wc);
  // Outside trunk/branches/tags (so the other tests don't see it): a
  // picture renamed and changed in one commit, then deleted.
  const art = path.join(dir, "old-art");
  svn(["copy", "-m", "Keep the old art", url + "/trunk/art", url + "/old-art"]);
  svn(["checkout", "-q", url + "/old-art", art]);
  svn(["move", "-q", "logo.bmp", "brand.bmp"], art);
  write(path.join(art, "brand.bmp"), logo(2));
  svn(["commit", "-q", "-m", "Rename the logo to brand"], art);
  svn(["delete", "-q", "brand.bmp"], art);
  svn(["commit", "-q", "-m", "Drop the brand picture"], art);
  svn(["update", "-q"], wc);
  // Local changes.
  write(path.join(wc, "src/motor.c"), "#include \"motor.h\"\n#include \"encoder.h\"\n\nvoid motor_init(void) {\n  pwm_setup(25000);\n}\n");
  write(path.join(wc, "docs/calibration.md"), "# Calibration\n");
  write(path.join(wc, "art/logo.bmp"), logo(2));
  write(path.join(wc, "art/icon.svg"), icon("#3080e0"));
  write(path.join(wc, "art/new.bmp"), bmp(40, 40, () => [240, 140, 40]));
  return wc;
}

function waitForPage(ms) {
  const until = Date.now() + ms;
  return new Promise((resolve, reject) => {
    const poll = () => http.get("http://localhost:34115/", r => { r.resume(); resolve(); })
      .on("error", () => Date.now() > until ? reject(new Error("the app didn't serve :34115")) : setTimeout(poll, 300));
    poll();
  });
}

module.exports = async () => {
  if (!fs.existsSync(bin)) throw new Error(bin + " is missing: run make ui-test (it builds it)");
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "trunkline-ui-"));
  const wc = fixture(dir);
  const cfg = path.join(dir, "cfg");
  // Scratch config and data folders: Preferences' "Add the menus" writes there, not into your home.
  const data = path.join(dir, "data");
  const cache = path.join(dir, "cache"); // History's saved logs too
  const env = { ...process.env, XDG_CONFIG_HOME: cfg, XDG_DATA_HOME: data, XDG_CACHE_HOME: cache };
  if (process.env.UI_XVFB) { // under xvfb-run: GTK must use its X display
    delete env.WAYLAND_DISPLAY;
    env.GDK_BACKEND = "x11";
  }
  const assetdir = path.join(root, "frontend/dist");
  const app = spawn(bin, ["-assetdir", assetdir, "-devserver", "localhost:34115"], { env, stdio: ["ignore", "ignore", "pipe"], detached: true });
  let log = "";
  app.stderr.on("data", d => { log = (log + d).slice(-4000); });
  try {
    await waitForPage(30_000);
  } catch (e) {
    try { process.kill(-app.pid); } catch { /* gone */ }
    throw new Error(e.message + "\n" + log);
  }
  fs.writeFileSync(state, JSON.stringify({ dir, wc, cfg, bin, assetdir, pid: app.pid, env: { XDG_CONFIG_HOME: cfg, XDG_DATA_HOME: data, XDG_CACHE_HOME: cache, GDK_BACKEND: env.GDK_BACKEND || "" } }));
  app.unref();
};
