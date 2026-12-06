#!/usr/bin/env node
/**
 * VitePress clean URLs emit `page.html`; MkDocs used directory URLs
 * (`page/`). Copy each rendered page to `page/index.html` so both shapes keep
 * working after the migration. Asset and link URLs are absolute, so the copy
 * loads unchanged from the deeper path.
 */
import { copyFile, mkdir, readdir } from "node:fs/promises";
import { basename, join, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const DIST = process.argv[2]
  ? resolve(process.cwd(), process.argv[2])
  : fileURLToPath(new URL("../.vitepress/dist", import.meta.url));

async function walk(dir) {
  const entries = await readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await walk(path)));
    } else {
      files.push(path);
    }
  }
  return files;
}

const files = await walk(DIST);
let copied = 0;

for (const file of files) {
  if (!file.endsWith(".html")) continue;
  const rel = relative(DIST, file);
  const name = basename(rel);
  if (name === "index.html" || name === "404.html") continue;

  const directory = join(DIST, rel.replace(/\.html$/, ""));
  await mkdir(directory, { recursive: true });
  await copyFile(file, join(directory, "index.html"));
  copied += 1;
}

console.log(`postbuild: wrote ${copied} directory-style pages`);
