<script setup lang="ts">
import { computed } from "vue";
import { useData, withBase } from "vitepress";
import { useSidebar } from "vitepress/theme-without-fonts";

const { page, lang } = useData();
const { hasSidebar } = useSidebar();
const year = new Date().getFullYear();

const locale = computed(() => (lang.value.startsWith("zh") ? "zh" : "en"));
const isZh = computed(() => locale.value === "zh");

const copy = computed(() =>
  isZh.value
    ? {
        tagline: "Solsynth 的产品指南、开发者文档与 API 参考。",
        products: "产品",
        reference: "参考",
        solsynth: "Solsynth",
        home: "首页",
        solarNetwork: "Solar Network",
        solwatt: "SolWatt",
        groovybox: "GroovyBox",
        maidkit: "MaidKit",
        snya: "Snya",
        goatcraft: "GoatCraft",
        api: "API 调试台",
        errors: "错误码",
        routing: "路由与网关",
        permissions: "权限系统",
        site: "solsynth.dev",
        github: "GitHub",
        agreement: "开发者协议",
        rights: "Solsynth 知识库",
        language: "语言",
      }
    : {
        tagline:
          "Product guides, developer documentation and the API reference for Solsynth.",
        products: "Products",
        reference: "Reference",
        solsynth: "Solsynth",
        home: "Home",
        solarNetwork: "Solar Network",
        solwatt: "SolWatt",
        groovybox: "GroovyBox",
        maidkit: "MaidKit",
        snya: "Snya",
        goatcraft: "GoatCraft",
        api: "API playground",
        errors: "Error codes",
        routing: "Routing and gateway",
        permissions: "Permission system",
        site: "solsynth.dev",
        github: "GitHub",
        agreement: "Developer agreement",
        rights: "the Solsynth knowledge base",
        language: "Language",
      },
);

function localePath(target: string): string {
  return withBase(`/${target}/`);
}

const productLinks = computed(() => [
  {
    label: copy.value.solarNetwork,
    href: localePath(`${locale.value}/solar-network`),
  },
  { label: copy.value.solwatt, href: localePath(`${locale.value}/solwatt`) },
  {
    label: copy.value.groovybox,
    href: localePath(`${locale.value}/groovybox`),
  },
  { label: copy.value.maidkit, href: localePath(`${locale.value}/maidkit`) },
  { label: copy.value.snya, href: localePath(`${locale.value}/snya`) },
  {
    label: copy.value.goatcraft,
    href: localePath(`${locale.value}/goatcraft`),
  },
]);

const referenceLinks = computed(() => [
  {
    label: copy.value.api,
    href: localePath(`${locale.value}/solar-network/apis/playground`),
  },
  {
    label: copy.value.errors,
    href: localePath(`${locale.value}/solar-network/apis/error-codes`),
  },
  {
    label: copy.value.routing,
    href: localePath(`${locale.value}/solar-network/developers/routing`),
  },
  {
    label: copy.value.permissions,
    href: localePath(`${locale.value}/solar-network/developers/permissions`),
  },
]);

const otherLocale = computed(() => (isZh.value ? "en" : "zh"));

function localeLinkFor(target: string): string {
  const relative = page.value.relativePath
    .replace(/^[^/]+\//, "")
    .replace(/(^|\/)index\.md$/, "$1")
    .replace(/\.md$/, "");
  return withBase(`/${target}/${relative}`);
}

const currentLocaleLink = computed(() => localeLinkFor(locale.value));
const otherLocaleLink = computed(() => localeLinkFor(otherLocale.value));
</script>

<template>
  <footer class="site-footer" :class="{ 'has-sidebar': hasSidebar }">
    <div class="footer-shell">
      <div class="footer-grid">
        <div class="footer-brand">
          <a :href="localePath(locale)" class="footer-mark" aria-label="Suki">
            <svg viewBox="0 0 64 64" fill="none" aria-hidden="true">
              <rect width="64" height="64" rx="16" fill="#f98900" />
              <path
                d="M13 20.2c7.2-2.3 13.2-1.7 18 1.7v25.4c-4.8-3.4-10.8-4-18-1.7V20.2Z"
                fill="#171618"
              />
              <path
                d="M51 20.2c-7.2-2.3-13.2-1.7-18 1.7v25.4c4.8-3.4 10.8-4 18-1.7V20.2Z"
                fill="#171618"
              />
            </svg>
            <span>Suki</span>
          </a>
          <p class="footer-tagline">
            {{ copy.tagline }}
          </p>
        </div>

        <nav class="footer-group" :aria-label="copy.products">
          <h2 class="footer-heading">
            {{ copy.products }}
          </h2>
          <a
            v-for="link in productLinks"
            :key="link.href"
            :href="link.href"
            class="footer-link"
          >
            {{ link.label }}
          </a>
        </nav>

        <nav class="footer-group" :aria-label="copy.reference">
          <h2 class="footer-heading">
            {{ copy.reference }}
          </h2>
          <a
            v-for="link in referenceLinks"
            :key="link.href"
            :href="link.href"
            class="footer-link"
          >
            {{ link.label }}
          </a>
        </nav>

        <nav class="footer-group" :aria-label="copy.solsynth">
          <h2 class="footer-heading">
            {{ copy.solsynth }}
          </h2>
          <a
            href="https://solsynth.dev"
            target="_blank"
            rel="noopener"
            class="footer-link"
          >
            {{ copy.site }}
          </a>
          <a
            href="https://github.com/Solsynth"
            target="_blank"
            rel="noopener"
            class="footer-link"
          >
            {{ copy.github }}
          </a>
          <a
            href="https://solsynth.dev/en/legal/solar-network-dev"
            target="_blank"
            rel="noopener"
            class="footer-link"
          >
            {{ copy.agreement }}
          </a>
        </nav>
      </div>

      <div class="footer-base">
        <p class="footer-copy">© {{ year }} Solsynth · {{ copy.rights }}</p>
        <div class="footer-locale" role="group" :aria-label="copy.language">
          <a
            :href="locale === 'en' ? currentLocaleLink : otherLocaleLink"
            class="locale-link"
            :class="{ 'is-current': locale === 'en' }"
            :aria-current="locale === 'en' ? 'page' : undefined"
          >
            English
          </a>
          <a
            :href="locale === 'zh' ? currentLocaleLink : otherLocaleLink"
            class="locale-link"
            :class="{ 'is-current': locale === 'zh' }"
            :aria-current="locale === 'zh' ? 'page' : undefined"
          >
            简体中文
          </a>
        </div>
      </div>
    </div>
  </footer>
</template>

<style scoped>
.site-footer {
  margin-top: auto;
  padding: 2rem var(--spacing-page) 0;
  border: 0;
  background: transparent;
}

@media (min-width: 960px) {
  .site-footer.has-sidebar {
    padding-right: 0;
    padding-left: calc(var(--vp-sidebar-width) + var(--spacing-page));
  }

  .site-footer.has-sidebar .footer-shell {
    max-width: none;
    margin-inline: 0;
    border-radius: var(--radius-card) 0 0 0;
  }
}

@media (min-width: 1440px) {
  .site-footer.has-sidebar {
    padding-left: calc(
      (100% - var(--vp-layout-max-width)) / 2 + var(--vp-sidebar-width) +
        var(--spacing-page)
    );
  }
}

.footer-shell {
  width: 100%;
  max-width: 76rem;
  margin-inline: auto;
  padding: 2.75rem clamp(1.25rem, 4vw, 2.25rem) 1.25rem;
  border-radius: var(--radius-card) var(--radius-card) 0 0;
  background: var(--surface-sheet);
}

.footer-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) repeat(3, minmax(0, 1fr));
  gap: 2.5rem;
}

.footer-brand {
  min-width: 0;
}

.footer-mark {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  color: var(--color-base-content);
  font-size: 1.0625rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  text-decoration: none;
}

.footer-mark svg {
  width: 24px;
  height: 24px;
  transition: transform var(--duration-base) var(--ease-back);
}

.footer-mark:hover {
  opacity: 0.9;
}

.footer-mark:hover svg {
  transform: scale(1.08) rotate(-4deg);
}

.footer-tagline {
  margin: 0.65rem 0 0;
  max-width: 20rem;
  color: var(--color-dim);
  font-size: 0.875rem;
  line-height: 1.65;
}

.footer-heading {
  margin: 0 0 0.65rem;
  color: var(--color-faint);
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.01em;
}

.footer-link {
  display: block;
  padding: 0.18rem 0;
  color: var(--color-dim);
  font-size: 0.8125rem;
  font-weight: 500;
  text-decoration: none;
  transition:
    color var(--duration-fast) var(--ease-out),
    transform var(--duration-fast) var(--ease-out);
}

.footer-link:hover {
  color: var(--color-primary);
  transform: translateX(3px);
}

.footer-base {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-top: 2.25rem;
  padding: 0.85rem 1rem;
  border-radius: var(--radius-chip);
  background: var(--surface-well-soft);
}

.footer-copy {
  margin: 0;
  color: var(--color-faint);
  font-size: 0.75rem;
}

.footer-locale {
  display: flex;
  align-items: center;
  gap: 0.35rem;
}

.locale-link {
  display: inline-flex;
  align-items: center;
  height: 26px;
  padding: 0 0.6rem;
  border: 0;
  border-radius: 9999px;
  background: var(--field-fill);
  color: var(--color-faint);
  font-size: 0.6875rem;
  font-weight: 600;
  text-decoration: none;
  transition:
    color var(--duration-fast) var(--ease-out),
    background-color var(--duration-fast) var(--ease-out),
    transform var(--duration-fast) var(--ease-out);
}

.locale-link:hover {
  background: var(--field-fill-hover);
  color: var(--color-base-content);
}

.locale-link:active {
  transform: scale(0.95);
}

.locale-link.is-current {
  background: color-mix(in oklab, var(--color-primary) 14%, transparent);
  color: var(--color-primary);
}

@media (max-width: 900px) {
  .footer-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 2rem;
  }

  .footer-brand {
    grid-column: 1 / -1;
  }
}

@media (max-width: 520px) {
  .footer-grid {
    grid-template-columns: 1fr;
  }

  .footer-base {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
