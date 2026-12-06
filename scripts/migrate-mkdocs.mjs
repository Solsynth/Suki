#!/usr/bin/env node
/**
 * Migrate the MkDocs Material sources in docs/en and docs/zh to VitePress.
 *
 * The content is edited in place, so the script is deliberately conservative:
 * it only rewrites syntax that VitePress does not understand and leaves the
 * prose, tables, links and code fences untouched.
 */
import { readdir, readFile, writeFile } from "node:fs/promises";
import { join, relative } from "node:path";

const ROOT = new URL("..", import.meta.url).pathname;
const DOCS = join(ROOT, "docs");
const LOCALES = ["en", "zh"];

const CONTAINER_MAP = {
  note: "info",
  tip: "tip",
  info: "info",
  warning: "warning",
  danger: "danger",
  error: "danger",
  example: "info",
  details: "details",
};

async function walk(dir) {
  const entries = await readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === "public" || entry.name.startsWith(".")) continue;
      files.push(...(await walk(path)));
    } else if (entry.name.endsWith(".md")) {
      files.push(path);
    }
  }
  return files;
}

function firstHeading(body) {
  const match = body.match(/^#{1,6}\s+(.+)$/m);
  return match ? match[1].replace(/[*_`]/g, "").trim() : null;
}

function firstParagraph(body) {
  const lines = body.split(/\r?\n/);
  let inFence = false;
  let collecting = false;
  const paragraph = [];
  for (const line of lines) {
    if (/^```/.test(line)) inFence = !inFence;
    if (inFence) continue;
    if (!collecting && /^\s*$/.test(line)) continue;
    if (!collecting && /^(#|!|>|\||-{2,}|`{3}|<)/.test(line.trim())) continue;
    collecting = true;
    if (/^\s*$/.test(line)) break;
    paragraph.push(line.trim());
  }
  if (!paragraph.length) return null;
  const text = paragraph
    .join(" ")
    .replace(/[*_`[\]]/g, "")
    .replace(/\([^)]*\)/g, "")
    .replace(/\s+/g, " ")
    .replace(/\s+([.,;:!?])/g, "$1")
    .trim();
  return text.length > 160 ? `${text.slice(0, 157).trimEnd()}…` : text;
}

function convertAdmonitions(body) {
  const lines = body.split(/\r?\n/);
  const out = [];
  for (let i = 0; i < lines.length; i += 1) {
    const match = lines[i].match(/^!!!\s+([a-zA-Z]+)(?:\s+"(.*)")?\s*$/);
    if (!match) {
      out.push(lines[i]);
      continue;
    }

    const [, rawType, title] = match;
    const type = CONTAINER_MAP[rawType.toLowerCase()] ?? "info";
    const header = title ? `::: ${type} ${title}` : `::: ${type}`;

    // Skip the blank line between the marker and the body.
    let j = i + 1;
    while (j < lines.length && /^\s*$/.test(lines[j])) j += 1;

    const block = [];
    while (j < lines.length) {
      const line = lines[j];
      if (/^\s*$/.test(line)) {
        block.push("");
        j += 1;
        continue;
      }
      if (/^( {4}|\t)/.test(line)) {
        block.push(line.replace(/^( {4}|\t)/, ""));
        j += 1;
        continue;
      }
      break;
    }

    // Trim trailing blank lines inside the container.
    while (block.length && block[block.length - 1] === "") block.pop();

    out.push(header);
    out.push(...block);
    out.push(":::");
    out.push("");
    i = j - 1;
  }
  return out.join("\n");
}

function normaliseFrontmatter(source, file) {
  const hasFrontmatter = source.startsWith("---\n");
  let frontmatter = "";
  let body = source;

  if (hasFrontmatter) {
    const end = source.indexOf("\n---", 4);
    if (end !== -1) {
      frontmatter = source.slice(0, end + 4);
      body = source.slice(end + 4).replace(/^\r?\n/, "");
    }
  }

  // MkDocs' `hide: - toc` maps to VitePress' `outline: false`.
  if (/^hide:\s*$/m.test(frontmatter)) {
    frontmatter = frontmatter.replace(
      /^hide:\s*\n(?:\s+-\s*[^\n]*\n?)+/m,
      (block) => (/- toc/.test(block) ? "outline: false\n" : ""),
    );
  }

  const titleMatch = frontmatter.match(/^title:\s*(.*)$/m);
  const title = titleMatch?.[1]?.trim().replace(/^["']|["']$/g, "");
  const heading = firstHeading(body);
  const fallbackTitle =
    heading ??
    relative(DOCS, file)
      .replace(/^[a-z]{2}\//, "")
      .replace(/\.md$/, "")
      .split("/")
      .pop()
      .replace(/-/g, " ");

  if (!frontmatter) {
    const description = firstParagraph(body);
    frontmatter = [
      "---",
      `title: ${JSON.stringify(title || fallbackTitle)}`,
      ...(description ? [`description: ${JSON.stringify(description)}`] : []),
      "---",
    ].join("\n");
  } else {
    if (!titleMatch || !title) {
      frontmatter = frontmatter.replace(
        /^title:\s*.*$/m,
        `title: ${JSON.stringify(fallbackTitle)}`,
      );
    }
    if (!/^description:/m.test(frontmatter)) {
      const description = firstParagraph(body);
      if (description) {
        frontmatter = frontmatter.replace(
          /^title:.*$/m,
          (line) => `${line}\ndescription: ${JSON.stringify(description)}`,
        );
      }
    }
  }

  return { frontmatter, body, title: title || fallbackTitle };
}

function convertLinks(body) {
  return body
    .replace(
      /<swagger-ui\s+src=["']openapi\.json["']\s*\/?>/g,
      "<ApiPlayground />",
    )
    .replace(/\]\(openapi\.json\)/g, "](/openapi.json)")
    .replace(
      /--out\s+\.\.\/\.\.\/docs\/en\/solar-network\/apis\/openapi\.json/g,
      "--out ../../docs/public/openapi.json",
    );
}

/* MkDocs renders the frontmatter title as the page heading; VitePress only
   renders a heading that exists in the Markdown. Add one where the page has
   none, so every route opens with a visible title. */
function ensureH1(body, title, file) {
  const rel = relative(DOCS, file);
  if (rel === "en/index.md" || rel === "zh/index.md") return body;
  if (rel.endsWith("/apis/playground.md")) return body;
  if (/^#\s+/m.test(body)) return body;

  const heading = title || firstHeading(body);
  if (!heading) return body;
  return `# ${heading}\n\n${body.replace(/^\s+/, "")}`;
}

for (const locale of LOCALES) {
  const files = await walk(join(DOCS, locale));
  let changed = 0;
  for (const file of files) {
    const source = await readFile(file, "utf8");
    const { frontmatter, body, title } = normaliseFrontmatter(source, file);
    const withHeading = ensureH1(body, title, file);
    const converted = `${frontmatter}\n\n${convertLinks(convertAdmonitions(withHeading)).trim()}\n`;
    if (converted !== source) {
      await writeFile(file, converted, "utf8");
      changed += 1;
    }
  }
  console.log(`${locale}: migrated ${changed} of ${files.length} pages`);
}
