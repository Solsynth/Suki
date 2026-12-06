/**
 * Compatibility shim for hosts whose build command is `vitepress build` from
 * the repository root (Cloudflare Pages' autodetected command, for example).
 * The real configuration lives in `docs/.vitepress/config.ts`; this file only
 * points VitePress at the `docs` source tree and the same output directory.
 *
 * The supported command is `bun run build`, which also regenerates the stats
 * counters and the directory-style URL copies.
 */
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { defineConfig } from "vitepress";
import base from "../docs/.vitepress/config";

const run = promisify(execFile);

export default defineConfig({
  ...base,
  srcDir: "docs",
  outDir: ".vitepress/dist",
  cacheDir: "docs/.vitepress/cache",
  async buildEnd() {
    // The package script runs this separately; the root command needs it too.
    const { stdout } = await run(process.execPath, [
      "scripts/postbuild.mjs",
      ".vitepress/dist",
    ]);
    if (stdout.trim()) process.stdout.write(stdout);
  },
});
