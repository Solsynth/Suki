import type { Theme } from "vitepress";
import DefaultTheme from "vitepress/theme-without-fonts";
import Layout from "./Layout.vue";
import ApiPlayground from "./components/ApiPlayground.vue";
import HomeShowcase from "./components/HomeShowcase.vue";
import "./styles/tokens.css";
import "./styles/base.css";
import "./styles/chrome.css";

export default {
  extends: DefaultTheme,
  Layout,
  enhanceApp({ app }) {
    app.component("ApiPlayground", ApiPlayground);
    app.component("HomeShowcase", HomeShowcase);
  },
} satisfies Theme;
