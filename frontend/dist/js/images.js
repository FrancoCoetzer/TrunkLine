"use strict";
// TrunkLine's page: image diffs.
// One of the page's scripts (index.html loads them in order); they share one
// global scope, so core.js's helpers and state are used here as they are.

// ---- Image diffs ---------------------------------------------------------------------------
//
// A changed picture shows as pictures, not "Cannot display": before and after
// side by side, a swipe between them, onion skin (after over before,
// see-through), or the pixels that differ. The bytes come from Go's
// /tl-image (app_images.go), straight from the AssetServer.

const IMAGE_FILE = /\.(png|jpe?g|gif|webp|svg|bmp|ico)$/i;
const IMAGE_MODES = [["sbs", "Side by side"], ["swipe", "Swipe"], ["onion", "Onion skin"], ["diff", "Difference"]];
const MAX_DIFF_PIXELS = 16e6; // the difference view works on a scaled-down copy of bigger pictures

function isImageFile(path) { return IMAGE_FILE.test(path || ""); }

// A working copy file (side "work": on disk, "base": as last updated), or a
// repository file at a revision (0: the latest).
function wcImageURL(wc, rel, side) { return "/tl-image?" + new URLSearchParams({ wc, rel, side, t: String(Date.now()) }); }
function repoImageURL(url, path, rev) { return "/tl-image?" + new URLSearchParams({ url, path: path || "", rev: String(rev || 0) }); }

function humanSize(n) {
  if (n < 1024) return n + " bytes";
  if (n < 1024 * 1024) return (n / 1024).toFixed(n < 10240 ? 1 : 0) + " KB";
  return (n / 1024 / 1024).toFixed(1) + " MB";
}

// loadImage fetches and decodes a picture: {url, img, w, h, size}; throws with Go's reason.
async function loadImage(src) {
  const r = await fetch(src);
  if (!r.ok) throw new Error((await r.text()).trim() || r.statusText);
  const blob = await r.blob();
  const url = URL.createObjectURL(blob);
  const img = new Image();
  img.src = url;
  try {
    await img.decode();
  } catch {
    URL.revokeObjectURL(url);
    throw new Error("it isn't a picture this window can read");
  }
  return { url, img, w: img.naturalWidth, h: img.naturalHeight, size: blob.size };
}

// forgetImages frees the pictures a diff area showed last.
function forgetImages(target) {
  for (const u of target._imgUrls || []) URL.revokeObjectURL(u);
  target._imgUrls = [];
}

// renderImageDiff shows before → after in target (a .diff area). Either may be
// null: a new or a deleted picture. textDiff, when given, is a function that
// returns the text diff, for a "Text diff" button (an SVG is text too).
async function renderImageDiff(target, before, after, textDiff) {
  forgetImages(target);
  target._diffText = undefined;
  const token = target._imgToken = {};
  target.replaceChildren(el("div", { class: "placeholder" }, "Loading the picture…"));
  let a = null, b = null;
  try {
    [a, b] = await Promise.all([before ? loadImage(before) : null, after ? loadImage(after) : null]);
  } catch (e) {
    if (target._imgToken === token) target.replaceChildren(el("div", { class: "placeholder" }, "Can't show the picture: " + e.message));
    return;
  }
  const loaded = [a, b].filter(Boolean);
  if (target._imgToken !== token) { // another file was picked meanwhile
    for (const x of loaded) URL.revokeObjectURL(x.url);
    return;
  }
  target._imgUrls = loaded.map(x => x.url);

  const bar = el("div", { class: "imgbar" });
  const stage = el("div", { class: "imgstage" });
  if (a && b) {
    let mode = IMAGE_MODES.some(([m]) => m === store("imgMode")) ? store("imgMode") : "sbs";
    const draw = () => stage.replaceChildren(IMAGE_VIEWS[mode](a, b));
    const seg = el("div", { class: "seg", role: "group", "aria-label": "Compare the pictures" });
    for (const [m, label] of IMAGE_MODES) {
      seg.append(el("button", { type: "button", "data-mode": m, "aria-pressed": String(m === mode), onclick: e => {
        mode = m;
        store("imgMode", m);
        for (const x of seg.children) x.setAttribute("aria-pressed", String(x === e.currentTarget));
        draw();
      } }, label));
    }
    const sizes = a.w === b.w && a.h === b.h ? "" : " (the sizes differ)";
    bar.append(seg, el("span", { class: "muted imginfo" },
      `Before ${a.w}×${a.h}, ${humanSize(a.size)} → after ${b.w}×${b.h}, ${humanSize(b.size)}${sizes}`));
    draw();
  } else {
    const x = a || b;
    bar.append(el("span", { class: "muted imginfo" }, `${a ? "Deleted" : "New"} picture: ${x.w}×${x.h}, ${humanSize(x.size)}`));
    stage.append(imageFigure(x, a ? "Before" : "After"));
  }
  if (textDiff) {
    bar.append(el("button", { type: "button", class: "ghost", onclick: async () => {
      forgetImages(target);
      target.replaceChildren(el("div", { class: "placeholder" }, "Loading…"));
      try { renderDiff(target, await textDiff()); } catch (e) { target.replaceChildren(el("div", { class: "placeholder" }, parseErr(e).message)); }
    } }, "Text diff"));
  }
  target.replaceChildren(el("div", { class: "imgdiff" }, bar, stage));
}

function imageFigure(x, label) {
  return el("figure", { class: "imgfig" }, el("figcaption", {}, label), el("div", { class: "checker" }, el("img", { src: x.url, alt: label })));
}

// stack puts after over before, top-left aligned at their own sizes, in a box
// as big as the bigger of the two (scaled down to fit). Returns {box, top}.
function stack(a, b) {
  const W = Math.max(a.w, b.w), H = Math.max(a.h, b.h);
  const pic = x => el("img", { src: x.url, alt: "", style: `width:${(x.w / W) * 100}%` });
  const top = pic(b);
  const box = el("div", { class: "imgstack checker", style: `aspect-ratio:${W}/${H};max-width:${W}px` }, pic(a), top);
  return { box, top };
}

function slider(label, left, right, value, onInput) {
  const input = el("input", { type: "range", min: "0", max: "100", value: String(value), "aria-label": label });
  input.addEventListener("input", () => onInput(Number(input.value)));
  onInput(value);
  return el("div", { class: "imgrange" }, el("span", {}, left), input, el("span", {}, right));
}

const IMAGE_VIEWS = {
  sbs: (a, b) => el("div", { class: "imgsbs" }, imageFigure(a, "Before"), imageFigure(b, "After")),

  // A divider you drag: before on its left, after on its right.
  swipe: (a, b) => {
    const { box, top } = stack(a, b);
    const line = el("div", { class: "divider" });
    box.append(line);
    const range = slider("Swipe between before and after", "Before", "After", 50, v => {
      top.style.clipPath = `inset(0 0 0 ${v}%)`;
      line.style.left = v + "%";
    });
    return el("div", { class: "imgcol" }, range, box);
  },

  // After over before, as see-through as the slider says.
  onion: (a, b) => {
    const { box, top } = stack(a, b);
    const range = slider("How much of after shows", "Before", "After", 50, v => { top.style.opacity = String(v / 100); });
    return el("div", { class: "imgcol" }, range, box);
  },

  diff: differenceView,
};

// differenceView marks the pixels that differ (magenta) on a faded copy of before.
function differenceView(a, b) {
  const W = Math.max(a.w, b.w), H = Math.max(a.h, b.h);
  const scale = Math.min(1, Math.sqrt(MAX_DIFF_PIXELS / (W * H)));
  const w = Math.max(1, Math.round(W * scale)), h = Math.max(1, Math.round(H * scale));
  const pixels = x => {
    const c = el("canvas", { width: String(w), height: String(h) });
    const g = c.getContext("2d", { willReadFrequently: true });
    g.drawImage(x.img, 0, 0, x.w * scale, x.h * scale);
    return g.getImageData(0, 0, w, h).data;
  };
  let pa, pb;
  try {
    pa = pixels(a);
    pb = pixels(b);
  } catch {
    return el("div", { class: "placeholder" }, "The difference view can't read these pictures; try the other views.");
  }
  const out = el("canvas", { width: String(w), height: String(h), "aria-label": "Pixels that differ" });
  const g = out.getContext("2d");
  const img = g.createImageData(w, h);
  const d = img.data;
  let changed = 0;
  for (let i = 0; i < d.length; i += 4) {
    const delta = Math.abs(pa[i] - pb[i]) + Math.abs(pa[i + 1] - pb[i + 1]) + Math.abs(pa[i + 2] - pb[i + 2]) + Math.abs(pa[i + 3] - pb[i + 3]);
    if (delta > 24) {
      d[i] = 255; d[i + 1] = 0; d[i + 2] = 200; d[i + 3] = 255;
      changed++;
    } else {
      const grey = 0.3 * pa[i] + 0.59 * pa[i + 1] + 0.11 * pa[i + 2];
      d[i] = d[i + 1] = d[i + 2] = 96 + grey * 0.35;
      d[i + 3] = pa[i + 3] * 0.6; // see-through where before was
    }
  }
  g.putImageData(img, 0, 0);
  const pct = (100 * changed / (w * h));
  const note = changed
    ? `${changed.toLocaleString()} pixels differ (${pct < 0.1 ? "under 0.1" : pct.toFixed(1)}%)${scale < 1 ? ", counted on a scaled-down copy" : ""}`
    : "No pixels differ.";
  return el("div", { class: "imgcol" }, el("div", { class: "muted imginfo", "data-changed": String(changed) }, note),
    el("div", { class: "checker imgcanvas" }, out));
}
