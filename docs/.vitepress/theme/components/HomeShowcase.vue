<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useData, withBase } from "vitepress";
import stats from "../data/stats.json";

const { lang } = useData();
const isZh = computed(() => lang.value.startsWith("zh"));
const homeRef = ref<HTMLElement | null>(null);
let observer: IntersectionObserver | null = null;

onMounted(() => {
  const root = homeRef.value;
  if (!root || typeof IntersectionObserver === "undefined") return;
  const targets = root.querySelectorAll<HTMLElement>("[data-reveal]");
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    targets.forEach((el) => el.classList.add("is-visible"));
    return;
  }
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          entry.target.classList.add("is-visible");
          observer?.unobserve(entry.target);
        }
      }
    },
    { threshold: 0.12, rootMargin: "0px 0px -32px 0px" },
  );
  targets.forEach((el) => observer?.observe(el));
});

onBeforeUnmount(() => {
  observer?.disconnect();
});

function formatNumber(value: number): string {
  return new Intl.NumberFormat(isZh.value ? "zh-CN" : "en-US").format(value);
}

const copy = computed(() =>
  isZh.value
    ? {
        kicker: "Solsynth 知识库",
        title: "关于 Solsynth，",
        titleLine: "都在这里。",
        lede: "产品指南、开发者文档与 API 参考。从一个产品开始，或者直接去调试台。",
        primary: "从 Solar Network 开始",
        secondary: "打开 API 调试台",
        indexLabel: "知识库目录",
        startLabel: "从这里开始",
        startTitle: "三条常见的路径",
        startLede: "第一次来，或者带着一个具体任务来，都可以从这三处进入。",
        referenceLabel: "参考",
        referenceTitle: "案头参考",
        referenceLede:
          "开发时真正会反复打开的东西：实时调试台、错误码、网关规则，以及 Solsynth 的标准。",
        page: "页",
        pages: "页",
        foot(services: number, operations: number, pages: number) {
          return `${services} 个服务，${formatNumber(operations)} 个 API 操作，${formatNumber(pages)} 个页面，两种语言。`;
        },
      }
    : {
        kicker: "Solsynth knowledge base",
        title: "Everything Solsynth,",
        titleLine: "written down.",
        lede: "Product guides, developer documentation and the API reference. Start with a product, or go straight to the playground.",
        primary: "Start with Solar Network",
        secondary: "Open the API playground",
        indexLabel: "Library index",
        startLabel: "Start here",
        startTitle: "Three common paths",
        startLede:
          "Whether this is your first visit or you arrived with a specific job, one of these is the way in.",
        referenceLabel: "Reference",
        referenceTitle: "The reference desk",
        referenceLede:
          "The things you keep coming back to while building: the live playground, the error registry, the gateway rules and the standards.",
        page: "page",
        pages: "pages",
        foot(services: number, operations: number, pages: number) {
          return `${services} services, ${formatNumber(operations)} API operations, ${formatNumber(pages)} pages, two languages.`;
        },
      },
);

const productIcons: Record<string, string> = {
  "solar-network": "/brand/products/solar-network.png",
  solwatt: "/brand/products/sol-watt.png",
  groovybox: "/brand/products/groovy-box.png",
  maidkit: "/brand/products/maid-kit.png",
  snya: "/brand/products/snya.png",
  goatcraft: "/brand/products/goatcraft.png",
  standards: "/brand/mark.svg",
};

const products = computed(() => {
  const locale = isZh.value ? "zh" : "en";
  const base = (section: string) => `/${locale}/${section}/`;
  const rows = isZh.value
    ? [
        {
          mark: "SN",
          name: "Solar Network",
          desc: "账号、帖子、聊天与社交平台。",
          link: base("solar-network"),
          section: "solar-network",
        },
        {
          mark: "SW",
          name: "SolWatt",
          desc: "工作区、邮件、看板与文件。",
          link: base("solwatt"),
          section: "solwatt",
        },
        {
          mark: "GB",
          name: "GroovyBox",
          desc: "跨平台音乐播放器。",
          link: base("groovybox"),
          section: "groovybox",
        },
        {
          mark: "MK",
          name: "MaidKit",
          desc: "SSH 服务器与运维工作台，以及 MaidCafe。",
          link: base("maidkit"),
          section: "maidkit",
        },
        {
          mark: "SN",
          name: "Snya",
          desc: "Solar Network 的 AI 伙伴与智能体客户端。",
          link: base("snya"),
          section: "snya",
        },
        {
          mark: "GC",
          name: "GoatCraft",
          desc: "Solsynth 的 Minecraft 服务器。",
          link: base("goatcraft"),
          section: "goatcraft",
        },
        {
          mark: "ST",
          name: "Standards",
          desc: "Solsynth 的设计与开发标准。",
          link: base("standards"),
          section: "standards",
        },
      ]
    : [
        {
          mark: "SN",
          name: "Solar Network",
          desc: "Accounts, posts, chat and the social platform.",
          link: base("solar-network"),
          section: "solar-network",
        },
        {
          mark: "SW",
          name: "SolWatt",
          desc: "Workspaces, mail, boards and files.",
          link: base("solwatt"),
          section: "solwatt",
        },
        {
          mark: "GB",
          name: "GroovyBox",
          desc: "The cross-platform music player.",
          link: base("groovybox"),
          section: "groovybox",
        },
        {
          mark: "MK",
          name: "MaidKit",
          desc: "SSH servers and operations, with MaidCafe.",
          link: base("maidkit"),
          section: "maidkit",
        },
        {
          mark: "S",
          name: "Snya",
          desc: "The Solar Network AI companion and agent client.",
          link: base("snya"),
          section: "snya",
        },
        {
          mark: "GC",
          name: "GoatCraft",
          desc: "The Solsynth Minecraft server.",
          link: base("goatcraft"),
          section: "goatcraft",
        },
        {
          mark: "ST",
          name: "Standards",
          desc: "How Solsynth designs and builds.",
          link: base("standards"),
          section: "standards",
        },
      ];
  return rows.map((row) => {
    const count = (stats.sections as Record<string, number>)[row.section] ?? 0;
    return {
      ...row,
      icon: productIcons[row.section],
      meta: `${count} ${count === 1 ? copy.value.page : copy.value.pages}`,
    };
  });
});

const paths = computed(() => {
  const locale = isZh.value ? "zh" : "en";
  return isZh.value
    ? [
        {
          kicker: "第一次使用 Solar Network",
          title: "从基础开始",
          desc: "创建账号、设置个人资料，理解这个网络如何运转。",
          link: `/${locale}/solar-network/`,
        },
        {
          kicker: "正在做集成",
          title: "发出第一个请求",
          desc: "打开调试台，填入令牌，直接对真实网关发起请求。",
          link: `/${locale}/solar-network/apis/playground`,
        },
        {
          kicker: "使用 SolWatt",
          title: "熟悉工作区",
          desc: "邮件、看板、文件、加密存档，以及它们背后的服务。",
          link: `/${locale}/solwatt/`,
        },
      ]
    : [
        {
          kicker: "New to Solar Network",
          title: "Start with the basics",
          desc: "Create an account, set up your profile and learn how the network works.",
          link: `/${locale}/solar-network/`,
        },
        {
          kicker: "Building an integration",
          title: "Send your first request",
          desc: "Open the playground, add a token and call any route on the live gateway.",
          link: `/${locale}/solar-network/apis/playground`,
        },
        {
          kicker: "Working in SolWatt",
          title: "Map the workspace",
          desc: "Mail, boards, files, encrypted saves and the services behind them.",
          link: `/${locale}/solwatt/`,
        },
      ];
});

const references = computed(() => {
  const locale = isZh.value ? "zh" : "en";
  return isZh.value
    ? [
        {
          title: "API 调试台",
          desc: `${formatNumber(stats.operations)} 个操作，覆盖 ${stats.services} 个服务，带请求与响应 schema。`,
          link: `/${locale}/solar-network/apis/playground`,
        },
        {
          title: "错误码",
          desc: "每个注册过的错误码，按返回它的服务分类。",
          link: `/${locale}/solar-network/apis/error-codes`,
        },
        {
          title: "路由与网关",
          desc: "Blade 如何把网关路径映射到服务。",
          link: `/${locale}/solar-network/developers/routing`,
        },
        {
          title: "标准",
          desc: "Solsynth 在代码、排版与媒体上遵循的原则。",
          link: `/${locale}/standards/`,
        },
      ]
    : [
        {
          title: "API playground",
          desc: `${formatNumber(stats.operations)} operations across ${stats.services} services, with request and response schemas.`,
          link: `/${locale}/solar-network/apis/playground`,
        },
        {
          title: "Error codes",
          desc: "Every registered code, grouped by the service that returns it.",
          link: `/${locale}/solar-network/apis/error-codes`,
        },
        {
          title: "Routing and gateway",
          desc: "How Blade maps a gateway path to a service.",
          link: `/${locale}/solar-network/developers/routing`,
        },
        {
          title: "Standards",
          desc: "The principles Solsynth uses for code, typography and media.",
          link: `/${locale}/standards/`,
        },
      ];
});

const primaryLink = computed(() =>
  withBase(`/${isZh.value ? "zh" : "en"}/solar-network/`),
);
const secondaryLink = computed(() =>
  withBase(`/${isZh.value ? "zh" : "en"}/solar-network/apis/playground`),
);
</script>

<template>
  <div ref="homeRef" class="home">
    <section class="hero">
      <div class="hero-copy">
        <p class="hero-kicker hero-enter" style="--d: 0ms">
          {{ copy.kicker }}
        </p>
        <h1 class="hero-title hero-enter" style="--d: 60ms">
          {{ copy.title }}<br />
          <span>{{ copy.titleLine }}</span>
        </h1>
        <p class="hero-lede hero-enter" style="--d: 120ms">
          {{ copy.lede }}
        </p>
        <div class="hero-actions hero-enter" style="--d: 180ms">
          <a class="button button-primary" :href="primaryLink">
            {{ copy.primary }}
          </a>
          <a class="button button-quiet" :href="secondaryLink">
            {{ copy.secondary }}
          </a>
        </div>
        <p class="hero-foot hero-enter" style="--d: 240ms">
          {{ copy.foot(stats.services, stats.operations, stats.pages) }}
        </p>
      </div>

      <nav class="hero-index" :aria-label="copy.indexLabel">
        <a
          v-for="(product, idx) in products"
          :key="product.link"
          class="index-row hero-enter"
          :style="{ '--d': `${80 + idx * 45}ms` }"
          :href="withBase(product.link)"
        >
          <span class="index-mark">
            <img
              :src="withBase(product.icon)"
              alt=""
              width="38"
              height="38"
              decoding="async"
            />
          </span>
          <span class="index-body">
            <span class="index-name">{{ product.name }}</span>
            <span class="index-desc">{{ product.desc }}</span>
          </span>
          <span class="index-meta">{{ product.meta }}</span>
        </a>
      </nav>
    </section>

    <section class="home-section reveal" data-reveal>
      <div class="section-head">
        <div>
          <p class="section-kicker">
            {{ copy.startLabel }}
          </p>
          <h2 class="section-title">
            {{ copy.startTitle }}
          </h2>
        </div>
        <p class="section-lede">
          {{ copy.startLede }}
        </p>
      </div>

      <div class="path-grid">
        <a
          v-for="(path, idx) in paths"
          :key="path.link"
          class="path-card"
          :style="{ '--stagger': `${idx * 70}ms` }"
          :href="withBase(path.link)"
        >
          <span class="path-kicker">{{ path.kicker }}</span>
          <span class="path-title">{{ path.title }}</span>
          <span class="path-desc">{{ path.desc }}</span>
        </a>
      </div>
    </section>

    <section class="reference reveal" data-reveal>
      <div class="reference-copy">
        <p class="section-kicker">
          {{ copy.referenceLabel }}
        </p>
        <h2 class="section-title">
          {{ copy.referenceTitle }}
        </h2>
        <p class="reference-lede">
          {{ copy.referenceLede }}
        </p>
      </div>

      <div class="reference-links">
        <a
          v-for="(reference, idx) in references"
          :key="reference.link"
          class="reference-link"
          :style="{ '--stagger': `${idx * 55}ms` }"
          :href="withBase(reference.link)"
        >
          <span class="reference-title">{{ reference.title }}</span>
          <span class="reference-desc">{{ reference.desc }}</span>
        </a>
      </div>
    </section>
  </div>
</template>

<style scoped>
.home {
  width: 100%;
  max-width: 76rem;
  margin-inline: auto;
  padding: 2rem clamp(1.25rem, 4vw, 2.25rem) 5rem;
}

.hero {
  display: grid;
  grid-template-columns: minmax(0, 1.08fr) minmax(0, 0.92fr);
  gap: clamp(2rem, 5vw, 5rem);
  align-items: start;
  padding-bottom: clamp(3rem, 7vw, 6rem);
}

.hero-kicker {
  margin: 0 0 1.25rem;
  color: var(--color-faint);
  font-size: 0.8125rem;
  font-weight: 700;
  letter-spacing: 0.01em;
}

.hero-title {
  margin: 0;
  max-width: 13ch;
  color: var(--color-base-content);
  font-size: clamp(2.75rem, 6vw, 4.5rem);
  font-weight: 800;
  letter-spacing: -0.045em;
  line-height: 0.98;
  text-wrap: balance;
}

.hero-title span {
  color: inherit;
}

.hero-lede {
  margin: 1.5rem 0 0;
  max-width: 34rem;
  color: var(--color-dim);
  font-size: 1.125rem;
  line-height: 1.65;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.65rem;
  margin-top: 2rem;
}

@keyframes hero-rise {
  from {
    opacity: 0;
    transform: translateY(14px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.hero-enter {
  animation: hero-rise 460ms var(--ease-out) both;
  animation-delay: var(--d, 0ms);
}

.reveal {
  opacity: 0;
  transform: translateY(18px);
  transition:
    opacity 500ms var(--ease-out),
    transform 500ms var(--ease-out);
}

.reveal.is-visible {
  opacity: 1;
  transform: translateY(0);
}

.reveal .path-card,
.reveal .reference-link {
  opacity: 0;
  transform: translateY(12px);
}

.reveal.is-visible .path-card,
.reveal.is-visible .reference-link {
  opacity: 1;
  transform: translateY(0);
  transition:
    opacity 420ms var(--ease-out) var(--stagger, 0ms),
    transform 420ms var(--ease-out) var(--stagger, 0ms),
    background-color var(--duration-base) var(--ease-out),
    box-shadow var(--duration-base) var(--ease-out);
}

.button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 44px;
  padding: 0 1.15rem;
  border-radius: 9999px;
  font-size: 0.875rem;
  font-weight: 700;
  text-decoration: none;
  transition:
    background-color var(--duration-base) var(--ease-out),
    color var(--duration-base) var(--ease-out),
    box-shadow var(--duration-base) var(--ease-out),
    transform var(--duration-fast) var(--ease-out);
}

.button:hover {
  transform: translateY(-1.5px);
}

.button:active {
  transform: translateY(0.5px) scale(0.975);
}

.button-primary {
  background: var(--color-primary);
  color: var(--color-primary-content);
}

.button-primary:hover {
  background: var(--color-primary-hover);
  color: var(--color-primary-content);
  box-shadow: 0 10px 24px -12px
    color-mix(in oklab, var(--color-primary) 75%, transparent);
}

.button-quiet {
  background: var(--color-base-200);
  color: var(--color-base-content);
}

.button-quiet:hover {
  background: var(--color-base-300);
  color: var(--color-base-content);
}

.hero-foot {
  margin: 1.5rem 0 0;
  color: var(--color-faint);
  font-size: 0.8125rem;
  font-variant-numeric: tabular-nums;
}

.hero-index {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.index-row {
  display: grid;
  grid-template-columns: 38px minmax(0, 1fr) auto;
  gap: 0.8rem;
  align-items: center;
  padding: 0.75rem 0.75rem;
  border-radius: 14px;
  background: color-mix(in oklab, var(--surface-raised) 80%, transparent);
  color: inherit;
  text-decoration: none;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    transform var(--duration-base) var(--ease-out);
}

.index-row:hover {
  background: var(--surface-raised-hover);
}

.index-row:active {
  transform: scale(0.992);
}

.index-mark {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  overflow: hidden;
  border-radius: 10px;
  background: transparent;
  transition:
    transform var(--duration-base) var(--ease-back),
    box-shadow var(--duration-base) var(--ease-out);
}

.index-mark img {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: inherit;
  object-fit: cover;
}

.index-row:hover .index-mark {
  transform: scale(1.06);
  box-shadow: 0 10px 20px -12px rgb(0 0 0 / 0.4);
}

.index-body {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
  transition: transform var(--duration-base) var(--ease-out);
}

.index-row:hover .index-body {
  transform: translateX(3px);
}

.index-name {
  color: var(--color-base-content);
  font-size: 0.9375rem;
  font-weight: 700;
  letter-spacing: -0.01em;
  transition: color var(--duration-fast) var(--ease-out);
}

.index-row:hover .index-name {
  color: var(--color-primary);
}

.index-desc {
  color: var(--color-faint);
  font-size: 0.8125rem;
  line-height: 1.4;
}

.index-meta {
  color: var(--color-faint);
  font-family: var(--font-mono);
  font-size: 0.625rem;
  white-space: nowrap;
  transition: color var(--duration-fast) var(--ease-out);
}

.index-row:hover .index-meta {
  color: var(--color-dim);
}

.home-section {
  padding-top: clamp(2rem, 5vw, 3.5rem);
}

.section-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 2rem;
  margin-bottom: 1.5rem;
}

.section-kicker {
  margin: 0 0 0.45rem;
  color: var(--color-primary);
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.01em;
}

.section-title {
  margin: 0;
  color: var(--color-base-content);
  font-size: clamp(1.5rem, 3vw, 2rem);
  font-weight: 800;
  letter-spacing: -0.028em;
  line-height: 1.1;
}

.section-lede {
  margin: 0;
  max-width: 28rem;
  color: var(--color-dim);
  font-size: 0.9375rem;
  line-height: 1.65;
}

.path-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.85rem;
}

.path-card {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  min-height: 11.5rem;
  padding: 1.25rem;
  border: 0;
  border-radius: var(--radius-card);
  background: var(--surface-raised);
  color: inherit;
  text-decoration: none;
  transition:
    background-color var(--duration-base) var(--ease-out),
    box-shadow var(--duration-base) var(--ease-out),
    transform var(--duration-base) var(--ease-out);
}

.path-card:hover {
  background: var(--surface-raised-hover);
  box-shadow: 0 16px 32px -26px rgb(0 0 0 / 0.45);
  transform: translateY(-2px);
}

.path-card:active {
  transform: translateY(-1px) scale(0.988);
}

.path-kicker {
  color: var(--color-primary);
  font-size: 0.6875rem;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.path-title {
  margin-top: auto;
  color: var(--color-base-content);
  font-size: 1.0625rem;
  font-weight: 700;
  letter-spacing: -0.015em;
  transition:
    color var(--duration-fast) var(--ease-out),
    transform var(--duration-base) var(--ease-out);
}

.path-card:hover .path-title {
  color: var(--color-primary);
  transform: translateX(2px);
}

.path-desc {
  color: var(--color-dim);
  font-size: 0.875rem;
  line-height: 1.55;
}

.reference {
  display: grid;
  grid-template-columns: minmax(0, 0.85fr) minmax(0, 1.15fr);
  gap: clamp(2rem, 5vw, 4rem);
  margin-top: clamp(3rem, 7vw, 5rem);
  padding: clamp(1.5rem, 4vw, 2.5rem);
  border-radius: var(--radius-sheet);
  background: var(--surface-tint);
}

.reference-copy {
  align-self: start;
}

.reference-lede {
  margin: 1rem 0 0;
  color: var(--color-dim);
  font-size: 0.9375rem;
  line-height: 1.7;
}

.reference-links {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.reference-link {
  display: grid;
  grid-template-columns: minmax(0, 11rem) minmax(0, 1fr);
  gap: 1rem;
  align-items: baseline;
  padding: 0.75rem 0.85rem;
  border-radius: var(--radius-chip);
  background: color-mix(in oklab, var(--surface-sheet) 58%, transparent);
  color: inherit;
  text-decoration: none;
  transition: background-color var(--duration-fast) var(--ease-out);
}

.reference-link:hover {
  background: var(--surface-sheet);
}

.reference-title {
  color: var(--color-base-content);
  font-size: 0.9375rem;
  font-weight: 700;
  transition:
    color var(--duration-fast) var(--ease-out),
    transform var(--duration-base) var(--ease-out);
}

.reference-link:hover .reference-title {
  color: var(--color-primary);
  transform: translateX(4px);
}

.reference-desc {
  color: var(--color-dim);
  font-size: 0.8125rem;
  line-height: 1.55;
}

@media (min-width: 960px) {
  .home {
    padding-top: calc(var(--vp-nav-height) + 2.5rem);
  }
}

@media (max-width: 900px) {
  .hero,
  .reference {
    grid-template-columns: 1fr;
  }

  .hero {
    gap: 2.5rem;
  }

  .path-grid {
    grid-template-columns: 1fr;
  }

  .path-card {
    min-height: 0;
  }

  .section-head {
    align-items: flex-start;
    flex-direction: column;
    gap: 0.75rem;
  }

  .reference-link {
    grid-template-columns: 1fr;
    gap: 0.2rem;
  }
}

@media (max-width: 520px) {
  .hero-title {
    font-size: 2.6rem;
  }

  .hero-lede {
    font-size: 1rem;
  }

  .button {
    width: 100%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hero-enter,
  .reveal,
  .reveal .path-card,
  .reveal .reference-link {
    animation: none;
    opacity: 1;
    transform: none;
    transition: none;
  }
}
</style>
