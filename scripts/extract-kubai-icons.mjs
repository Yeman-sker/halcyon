#!/usr/bin/env node
// Extracts authentic Kubai Icons (Duotone style) from the downloaded Kubai
// bundle into assets/icons/*.svg so Halcyon runs 100% offline with zero
// hand-drawn substitutes.
//
// Source: https://icons.kubai.design/icons/?style=duotone (v0.22.0)

import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const outDir = path.resolve(__dirname, "../assets/icons");
const duotoneBundlePath = process.argv[2] || "/tmp/kubai/_duotone.js";
const lineBundlePath = process.argv[3] || "/tmp/kubai/_line.js";

const DUOTONE_ICONS = [
  // Frameless Duotone controls & actions
  "sync",
  "share",
  "copy",
  "download",
  "eye-off",
  "folder-open",
  "circle-check",
  "info",
  "trash",

  // Top floating pill nav (4 tabs)
  "sun",
  "chart-column-increasing",
  "utensils",
  "hourglass",

  // Semantic micro-icons
  "hiking-boot",
  "flame",
  "route",
  "ladder",
  "egg",
  "droplet",
  "dumbbell",
  "moon-star",
  "shield-alert",
  "weight-scale",
];

// Unframed Kubai Line icons used inside buttons/links to avoid box-inside-circle nesting
const LINE_ICONS = [
  "plus",
  "minus",
  "x",
  "chevron-down",
  "arrow-up-right",
];

async function loadMap(bundlePath) {
  const mod = await import(bundlePath);
  const raw = mod.default || mod;
  const list = Array.isArray(raw) ? raw : Object.values(raw);
  const byName = new Map();
  for (const item of list) {
    if (item && item.name && item.markup) {
      byName.set(item.name, item);
    }
  }
  return byName;
}

const duotoneMap = await loadMap(duotoneBundlePath);
const lineMap = await loadMap(lineBundlePath);

fs.mkdirSync(outDir, { recursive: true });

function writeSet(names, map, styleLabel) {
  let n = 0;
  for (const name of names) {
    const ic = map.get(name);
    if (!ic) {
      throw new Error(`Kubai ${styleLabel} icon not found in bundle: ${name}`);
    }
    const vb = ic.viewBox || "0 0 16 16";
    const body = ic.markup.replaceAll("__K__", `kd-${name}`);
    const svg =
      `<!-- Kubai Icons ${styleLabel} (${name}) · https://icons.kubai.design -->\n` +
      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${vb}" width="16" height="16">${body}</svg>\n`;
    fs.writeFileSync(path.join(outDir, `${name}.svg`), svg, "utf8");
    n++;
  }
  return n;
}

const c1 = writeSet(DUOTONE_ICONS, duotoneMap, "Duotone");
const c2 = writeSet(LINE_ICONS, lineMap, "Line");

console.log(`Extracted ${c1} Duotone + ${c2} unframed Line Kubai SVGs (${c1 + c2} total) to ${outDir}`);
