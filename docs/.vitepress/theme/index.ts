import { nextTick } from "vue";
import type { Theme } from "vitepress";
import DefaultTheme from "vitepress/theme-without-fonts";
import Layout from "./Layout.vue";
import ApiPlayground from "./components/ApiPlayground.vue";
import HomeShowcase from "./components/HomeShowcase.vue";
import { sectionFromPath } from "./lib/sections";
import "./styles/tokens.css";
import "./styles/base.css";
import "./styles/chrome.css";

function supportsViewTransitions(): boolean {
  return (
    typeof document !== "undefined" &&
    "startViewTransition" in document &&
    !window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

function applySectionColor(href: string): void {
  const path = new URL(href, window.location.origin).pathname;
  const section = sectionFromPath(path);
  if (section) {
    document.documentElement.dataset.section = section;
  } else {
    delete document.documentElement.dataset.section;
  }
}

export default {
  extends: DefaultTheme,
  Layout,
  enhanceApp({ app, router }) {
    app.component("ApiPlayground", ApiPlayground);
    app.component("HomeShowcase", HomeShowcase);

    if (typeof window !== "undefined") {
      let currentPath = window.location.pathname;
      applySectionColor(currentPath);

      router.onAfterRouteChange = (href) => {
        applySectionColor(href);
      };

      router.onAfterPageLoad = async (href) => {
        const nextPath = new URL(href, window.location.origin).pathname;
        const pathChanged = nextPath !== currentPath;
        currentPath = nextPath;
        applySectionColor(nextPath);

        if (!pathChanged || !supportsViewTransitions()) return;

        await new Promise<void>((resolveReady) => {
          (document as any).startViewTransition(async () => {
            resolveReady();
            await Promise.resolve();
            await nextTick();
          });
        });
      };
    }
  },
} satisfies Theme;
