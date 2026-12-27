import { defineConfig } from "vitepress";
import { createSidebar } from "./sidebar";
import { SECTION_SLUGS } from "./theme/lib/sections";

const SITE = "https://kb.solsynth.dev";
const TITLE = "Suki";
const DESCRIPTION =
  "The Solsynth knowledge base: guides for Solar Network, SolWatt, GroovyBox, MaidKit, Snya and GoatCraft, plus the Solar Network API reference and playground.";

const ZH_DESCRIPTION =
  "Solsynth 知识库：Solar Network、SolWatt、GroovyBox、MaidKit、Snya 与 GoatCraft 的使用指南，以及 Solar Network API 参考与调试台。";

const SECTION_INIT_SCRIPT = `(() => {
  try {
    var match = location.pathname.match(/^\\/(?:en|zh)\\/([^/]+)(?:\\/|$)/);
    if (match && ${JSON.stringify(SECTION_SLUGS)}.indexOf(match[1]) !== -1) {
      document.documentElement.dataset.section = match[1];
    }
  } catch {}
})();`;

const searchTranslations = {
  en: {
    button: { buttonText: "Search", buttonAriaLabel: "Search" },
    modal: {
      displayDetails: "Display detailed list",
      resetButtonTitle: "Reset search",
      backButtonTitle: "Close search",
      noResultsText: "No results for",
      footer: {
        selectText: "to select",
        selectKeyAriaLabel: "Enter",
        navigateText: "to navigate",
        navigateUpKeyAriaLabel: "Arrow up",
        navigateDownKeyAriaLabel: "Arrow down",
        closeText: "to close",
        closeKeyAriaLabel: "Escape",
      },
    },
  },
  zh: {
    button: { buttonText: "搜索", buttonAriaLabel: "搜索" },
    modal: {
      displayDetails: "显示详细列表",
      resetButtonTitle: "重置搜索",
      backButtonTitle: "关闭搜索",
      noResultsText: "没有找到结果：",
      footer: {
        selectText: "选择",
        selectKeyAriaLabel: "回车",
        navigateText: "切换",
        navigateUpKeyAriaLabel: "上方向键",
        navigateDownKeyAriaLabel: "下方向键",
        closeText: "关闭",
        closeKeyAriaLabel: "Esc",
      },
    },
  },
} as const;

const sharedTheme = {
  logo: "/brand/mark.svg",
  siteTitle: TITLE,
  externalLinkIcon: true,
  socialLinks: [
    { icon: "github" as const, link: "https://github.com/Solsynth" },
  ],
};

const enTheme = {
  ...sharedTheme,
  nav: [
    {
      text: "Products",
      activeMatch:
        "^/en/(solar-network/(?!apis/)|solwatt/|groovybox/|maidkit/|snya/|goatcraft/)",
      items: [
        { text: "Solar Network", link: "/en/solar-network/" },
        { text: "SolWatt", link: "/en/solwatt/" },
        { text: "GroovyBox", link: "/en/groovybox/" },
        { text: "MaidKit", link: "/en/maidkit/" },
        { text: "Snya", link: "/en/snya/" },
        { text: "GoatCraft", link: "/en/goatcraft/" },
      ],
    },
    {
      text: "API",
      link: "/en/solar-network/apis/playground",
      activeMatch: "/en/solar-network/apis/",
    },
    {
      text: "Standards",
      link: "/en/standards/",
      activeMatch: "/en/standards/",
    },
  ],
  sidebar: createSidebar("en"),
  search: {
    provider: "local" as const,
    options: {
      detailedView: "auto" as const,
      translations: searchTranslations.en,
    },
  },
  outline: { level: [2, 3] as [number, number], label: "On this page" },
  lastUpdated: {
    text: "Updated",
    formatOptions: { dateStyle: "medium" as const, forceLocale: true },
  },
  docFooter: { prev: "Previous", next: "Next" },
  sidebarMenuLabel: "Menu",
  returnToTopLabel: "Back to top",
  darkModeSwitchLabel: "Appearance",
  lightModeSwitchTitle: "Switch to light theme",
  darkModeSwitchTitle: "Switch to dark theme",
  langMenuLabel: "Language",
  notFound: {
    title: "Page not found",
    quote:
      "This page is not in the library. Try the search, or start from a product guide.",
    linkLabel: "Go to the library",
    linkText: "Open the home page",
  },
};

const zhTheme = {
  ...sharedTheme,
  nav: [
    {
      text: "产品",
      activeMatch:
        "^/zh/(solar-network/(?!apis/)|solwatt/|groovybox/|maidkit/|snya/|goatcraft/)",
      items: [
        { text: "Solar Network", link: "/zh/solar-network/" },
        { text: "SolWatt", link: "/zh/solwatt/" },
        { text: "GroovyBox", link: "/zh/groovybox/" },
        { text: "MaidKit", link: "/zh/maidkit/" },
        { text: "Snya", link: "/zh/snya/" },
        { text: "GoatCraft", link: "/zh/goatcraft/" },
      ],
    },
    {
      text: "API",
      link: "/zh/solar-network/apis/playground",
      activeMatch: "/zh/solar-network/apis/",
    },
    { text: "标准", link: "/zh/standards/", activeMatch: "/zh/standards/" },
  ],
  sidebar: createSidebar("zh"),
  search: {
    provider: "local" as const,
    options: {
      detailedView: "auto" as const,
      translations: searchTranslations.zh,
    },
  },
  outline: { level: [2, 3] as [number, number], label: "本页目录" },
  lastUpdated: {
    text: "更新于",
    formatOptions: { dateStyle: "medium" as const, forceLocale: true },
  },
  docFooter: { prev: "上一页", next: "下一页" },
  sidebarMenuLabel: "菜单",
  returnToTopLabel: "回到顶部",
  darkModeSwitchLabel: "外观",
  lightModeSwitchTitle: "切换到浅色模式",
  darkModeSwitchTitle: "切换到深色模式",
  langMenuLabel: "语言",
  notFound: {
    title: "页面不存在",
    quote: "这个页面不在知识库里。试试搜索，或者从产品指南重新开始。",
    linkLabel: "返回首页",
    linkText: "打开知识库首页",
  },
};

export default defineConfig({
  lang: "en",
  title: TITLE,
  description: DESCRIPTION,
  cleanUrls: true,
  lastUpdated: true,
  // Both the package script and the root shim publish to the repository-root
  // `.vitepress/dist`, which is what Cloudflare Pages expects.
  outDir: "../.vitepress/dist",
  sitemap: { hostname: SITE },
  themeConfig: {
    ...sharedTheme,
    search: {
      provider: "local" as const,
      options: {
        detailedView: "auto" as const,
        translations: searchTranslations.en,
      },
    },
  },
  head: [
    ["script", {}, SECTION_INIT_SCRIPT],
    ["link", { rel: "icon", type: "image/svg+xml", href: "/favicon.svg" }],
    ["link", { rel: "icon", type: "image/png", href: "/favicon.png" }],
    ["link", { rel: "apple-touch-icon", href: "/favicon.png" }],
    [
      "meta",
      {
        name: "theme-color",
        content: "#171618",
        media: "(prefers-color-scheme: dark)",
      },
    ],
    [
      "meta",
      {
        name: "theme-color",
        content: "#faf7f9",
        media: "(prefers-color-scheme: light)",
      },
    ],
    ["meta", { name: "color-scheme", content: "dark light" }],
    ["meta", { name: "robots", content: "index, follow" }],
    ["meta", { property: "og:site_name", content: TITLE }],
    ["meta", { property: "og:type", content: "website" }],
    ["meta", { name: "twitter:card", content: "summary_large_image" }],
    ["meta", { name: "twitter:site", content: "@solsynth" }],
    [
      "link",
      {
        rel: "preload",
        href: "/fonts/Nunito-Regular.woff2",
        as: "font",
        type: "font/woff2",
        crossorigin: "",
      },
    ],
    [
      "link",
      {
        rel: "preload",
        href: "/fonts/Nunito-SemiBold.woff2",
        as: "font",
        type: "font/woff2",
        crossorigin: "",
      },
    ],
    [
      "link",
      {
        rel: "preload",
        href: "/fonts/Nunito-Bold.woff2",
        as: "font",
        type: "font/woff2",
        crossorigin: "",
      },
    ],
    [
      "link",
      {
        rel: "preload",
        href: "/fonts/IBMPlexMono-Regular.woff2",
        as: "font",
        type: "font/woff2",
        crossorigin: "",
      },
    ],
  ],
  locales: {
    en: {
      label: "English",
      lang: "en",
      link: "/en/",
      title: TITLE,
      description: DESCRIPTION,
      themeConfig: enTheme,
    },
    zh: {
      label: "简体中文",
      lang: "zh-CN",
      link: "/zh/",
      title: TITLE,
      description: ZH_DESCRIPTION,
      themeConfig: zhTheme,
    },
  },
  markdown: {
    lineNumbers: true,
    theme: { light: "github-light", dark: "github-dark" },
  },
  transformPageData(pageData) {
    const relative = pageData.relativePath
      .replace(/(^|\/)index\.md$/, "$1")
      .replace(/\.md$/, "");
    const url = relative === "" ? `${SITE}/en/` : `${SITE}/${relative}`;
    const title = pageData.title || TITLE;
    const description = pageData.description || "";
    const locale = pageData.relativePath.startsWith("zh/") ? "zh_CN" : "en_US";

    pageData.frontmatter.head ??= [];
    pageData.frontmatter.head.push(
      ["link", { rel: "canonical", href: url }],
      ["meta", { property: "og:url", content: url }],
      ["meta", { property: "og:title", content: title }],
      ["meta", { property: "og:description", content: description }],
      ["meta", { property: "og:locale", content: locale }],
      ["meta", { name: "twitter:title", content: title }],
      ["meta", { name: "twitter:description", content: description }],
    );
  },
});
