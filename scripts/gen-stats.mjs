#!/usr/bin/env node
import { readFile, readdir, writeFile, mkdir } from "node:fs/promises";
import { join } from "node:path";

const ROOT = new URL("..", import.meta.url).pathname;
const spec = JSON.parse(
  await readFile(join(ROOT, "docs/public/openapi.json"), "utf8"),
);

let operations = 0;
const services = new Set();
for (const [path, methods] of Object.entries(spec.paths ?? {})) {
  for (const [method, operation] of Object.entries(methods)) {
    if (
      !["get", "post", "put", "patch", "delete", "head", "options"].includes(
        method,
      )
    ) {
      continue;
    }
    operations += 1;
    for (const tag of operation.tags ?? []) services.add(tag);
    if (!operation.tags?.length && path.startsWith("/stargate"))
      services.add("Stargate");
  }
}

async function countPages(locale, section) {
  const dir = section
    ? join(ROOT, "docs", locale, section)
    : join(ROOT, "docs", locale);
  const entries = await readdir(dir, { recursive: true, withFileTypes: true });
  return entries.filter((entry) => entry.isFile() && entry.name.endsWith(".md"))
    .length;
}

const sections = [
  "solar-network",
  "solwatt",
  "groovybox",
  "termian",
  "maidkit",
  "goatcraft",
  "standards",
];
const sectionPages = {};
for (const section of sections) {
  sectionPages[section] = await countPages("en", section);
}

const stats = {
  operations,
  services: services.size,
  paths: Object.keys(spec.paths ?? {}).length,
  pages: (await countPages("en")) + (await countPages("zh")),
  version: spec.info?.version ?? "",
  sections: sectionPages,
};

await mkdir(join(ROOT, "docs/.vitepress/theme/data"), { recursive: true });
await writeFile(
  join(ROOT, "docs/.vitepress/theme/data/stats.json"),
  `${JSON.stringify(stats, null, 2)}\n`,
);

console.log(
  `stats: ${stats.services} services, ${stats.operations} operations, ${stats.paths} paths, ${stats.pages} pages`,
);
