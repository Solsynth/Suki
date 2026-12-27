import { existsSync, readFileSync, readdirSync } from "node:fs";
import { basename, join } from "node:path";
import { fileURLToPath } from "node:url";

const DOCS = fileURLToPath(new URL("..", import.meta.url));

type Locale = "en" | "zh";

interface SidebarItem {
  text: string;
  link?: string;
  collapsed?: boolean;
  items?: SidebarItem[];
}

const LABELS = {
  en: {
    solarNetwork: "Solar Network",
    start: "Start here",
    social: "Posts and community",
    messaging: "Chat and notifications",
    media: "Media",
    account: "Account and rewards",
    platform: "Platform",
    clients: "Clients",
    more: "More",
    developers: "Open Platform",
    apis: "API Reference",
    solwatt: "SolWatt",
    goatcraft: "GoatCraft",
    groovybox: "GroovyBox",
    maidkit: "MaidKit",
    snya: "Snya",
    standards: "Standards",
    guide: "Guide",
  },
  zh: {
    solarNetwork: "Solar Network",
    start: "从这里开始",
    social: "帖子与社群",
    messaging: "聊天与通知",
    media: "媒体",
    account: "账号与奖励",
    platform: "平台功能",
    clients: "客户端",
    more: "更多",
    developers: "开放平台",
    apis: "API 参考",
    solwatt: "SolWatt",
    goatcraft: "GoatCraft",
    groovybox: "GroovyBox",
    maidkit: "MaidKit",
    snya: "Snya",
    standards: "标准",
    guide: "指南",
  },
} as const;

const SOLAR_GROUPS: Record<
  Locale,
  Array<{ key: keyof (typeof LABELS)["en"]; files: string[] }>
> = {
  en: [
    {
      key: "start",
      files: [
        "index",
        "account",
        "account-status",
        "connection",
        "multi-factor-login",
        "qr-login",
        "solarpass-factors",
      ],
    },
    {
      key: "social",
      files: [
        "posts",
        "post-collections",
        "post-subscriptions",
        "publisher",
        "publisher-rating",
        "tag-ownership",
        "sponsored-posts",
        "sticker",
        "block-mute",
        "realm-permissions",
        "activitypub",
      ],
    },
    {
      key: "messaging",
      files: [
        "chat",
        "chat-reactions",
        "e2ee-chat",
        "notification-preferences",
        "solar-network-push",
      ],
    },
    { key: "media", files: ["solink"] },
    {
      key: "account",
      files: [
        "wallet",
        "checkin",
        "progression",
        "calendar",
        "notable-days",
        "apple-wallet",
        "stellar-program",
        "tickets",
      ],
    },
    {
      key: "platform",
      files: [
        "surveys",
        "semantic-search",
        "thoughts",
        "plugins",
        "punishment",
        "social-credit",
      ],
    },
    { key: "clients", files: ["termian"] },
  ],
  zh: [
    {
      key: "start",
      files: [
        "index",
        "account",
        "account-status",
        "connection",
        "multi-factor-login",
        "qr-login",
        "solarpass-factors",
      ],
    },
    {
      key: "social",
      files: [
        "posts",
        "post-collections",
        "post-subscriptions",
        "publisher",
        "publisher-rating",
        "tag-ownership",
        "sponsored-posts",
        "sticker",
        "block-mute",
        "realm-permissions",
        "activitypub",
      ],
    },
    {
      key: "messaging",
      files: [
        "chat",
        "chat-reactions",
        "e2ee-chat",
        "notification-preferences",
        "solar-network-push",
      ],
    },
    { key: "media", files: ["solink"] },
    {
      key: "account",
      files: [
        "wallet",
        "checkin",
        "progression",
        "calendar",
        "notable-days",
        "apple-wallet",
        "stellar-program",
        "tickets",
      ],
    },
    {
      key: "platform",
      files: [
        "surveys",
        "semantic-search",
        "thoughts",
        "plugins",
        "punishment",
        "social-credit",
      ],
    },
    { key: "clients", files: ["termian"] },
  ],
};

const DEVELOPER_ORDER = [
  "index",
  "routing",
  "oauth",
  "permissions",
  "modules",
  "file-upload",
  "chat",
  "chat-reactions",
  "e2ee",
  "realtime-call",
  "presence-activity",
  "post-subscriptions",
  "tag-ownership",
];

const API_ORDER = [
  "index",
  "playground",
  "stargate",
  "sphere",
  "messager",
  "pulsar",
  "metoer",
  "filesystem",
  "blade",
  "error-codes",
];

const PRODUCT_ORDER: Record<string, string[]> = {
  solwatt: [
    "index",
    "valve",
    "ideask",
    "flywheel",
    "persona",
    "express",
    "postal",
  ],
  goatcraft: ["index", "getting-started", "auth", "culture"],
  maidkit: ["index", "maidcafe"],
  snya: ["index", "plugins"],
  standards: [
    "index",
    "island-ui",
    "programming",
    "typography",
    "media-production",
  ],
  groovybox: ["index", "architecture", "plugins"],
};

function titleFromFile(locale: Locale, relativePath: string): string {
  const path = join(DOCS, locale, relativePath);
  if (!existsSync(path)) return basename(relativePath, ".md");
  const source = readFileSync(path, "utf8");
  const frontmatter = source.match(/^---\n([\s\S]*?)\n---/);
  const title = frontmatter?.[1].match(/^title:\s*(.+)$/m)?.[1];
  if (title) {
    return title.trim().replace(/^["']|["']$/g, "");
  }
  const heading = source.match(/^#\s+(.+)$/m)?.[1];
  return heading?.replace(/[*_`]/g, "").trim() || basename(relativePath, ".md");
}

function linkFor(locale: Locale, relativePath: string): string {
  const clean = relativePath.replace(/\.md$/, "");
  if (clean.endsWith("index")) {
    return `/${locale}/${clean.replace(/index$/, "")}`;
  }
  return `/${locale}/${clean}`;
}

function item(locale: Locale, relativePath: string): SidebarItem {
  return {
    text: titleFromFile(locale, relativePath),
    link: linkFor(locale, relativePath),
  };
}

function filesIn(locale: Locale, dir: string): string[] {
  const path = join(DOCS, locale, dir);
  if (!existsSync(path)) return [];
  return readdirSync(path)
    .filter((file) => file.endsWith(".md"))
    .map((file) => `${dir}/${file}`);
}

function orderedFiles(locale: Locale, dir: string, order: string[]): string[] {
  const files = filesIn(locale, dir);
  const byName = new Map(files.map((file) => [basename(file, ".md"), file]));
  const ordered = order
    .map((name) => byName.get(name))
    .filter(Boolean) as string[];
  const rest = files
    .filter((file) => !order.includes(basename(file, ".md")))
    .sort((a, b) =>
      titleFromFile(locale, a).localeCompare(titleFromFile(locale, b), locale),
    );
  return [...ordered, ...rest];
}

function group(
  text: string,
  items: SidebarItem[],
  collapsed = true,
): SidebarItem | null {
  return items.length ? { text, collapsed, items } : null;
}

function solarNetworkSidebar(locale: Locale): SidebarItem {
  const labels = LABELS[locale];
  const top = new Map(
    filesIn(locale, "solar-network").map((file) => [
      basename(file, ".md"),
      item(locale, file),
    ]),
  );

  const used = new Set<string>();
  const groups: SidebarItem[] = [];

  for (const definition of SOLAR_GROUPS[locale]) {
    const items: SidebarItem[] = [];
    for (const name of definition.files) {
      used.add(name);
      const entry = top.get(name);
      if (entry) items.push(entry);
    }
    const built = group(
      labels[definition.key],
      items,
      definition.key !== "start",
    );
    if (built) groups.push(built);
  }

  const remaining = [...top.entries()]
    .filter(([name]) => !used.has(name))
    .sort(([, a], [, b]) => a.text.localeCompare(b.text, locale))
    .map(([, entry]) => entry);
  const more = group(labels.more, remaining, true);
  if (more) groups.push(more);

  const developers = group(
    labels.developers,
    orderedFiles(locale, "solar-network/developers", DEVELOPER_ORDER).map(
      (file) => item(locale, file),
    ),
    true,
  );
  if (developers) groups.push(developers);

  const apis = group(
    labels.apis,
    orderedFiles(locale, "solar-network/apis", API_ORDER).map((file) =>
      item(locale, file),
    ),
    true,
  );
  if (apis) groups.push(apis);

  return { text: labels.solarNetwork, collapsed: false, items: groups };
}

function productSidebar(
  locale: Locale,
  product: string,
  label: string,
): SidebarItem {
  return {
    text: label,
    collapsed: false,
    items: orderedFiles(
      locale,
      product,
      PRODUCT_ORDER[product] ?? ["index"],
    ).map((file) => item(locale, file)),
  };
}

export function createSidebar(locale: Locale): Record<string, SidebarItem[]> {
  const labels = LABELS[locale];
  return {
    [`/${locale}/solar-network/`]: [solarNetworkSidebar(locale)],
    [`/${locale}/solwatt/`]: [
      productSidebar(locale, "solwatt", labels.solwatt),
    ],
    [`/${locale}/goatcraft/`]: [
      productSidebar(locale, "goatcraft", labels.goatcraft),
    ],
    [`/${locale}/groovybox/`]: [
      productSidebar(locale, "groovybox", labels.groovybox),
    ],
    [`/${locale}/maidkit/`]: [
      productSidebar(locale, "maidkit", labels.maidkit),
    ],
    [`/${locale}/snya/`]: [productSidebar(locale, "snya", labels.snya)],
    [`/${locale}/standards/`]: [
      productSidebar(locale, "standards", labels.standards),
    ],
  };
}

export const localeLabels = LABELS;
