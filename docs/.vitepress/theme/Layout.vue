<script setup lang="ts">
import { nextTick, provide } from "vue";
import { useData } from "vitepress";
import DefaultTheme from "vitepress/theme-without-fonts";
import SiteFooter from "./components/SiteFooter.vue";

const { frontmatter, isDark } = useData();

function enableTransitions(): boolean {
  return (
    typeof document !== "undefined" &&
    "startViewTransition" in document &&
    !window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

provide("toggle-appearance", async (event?: MouseEvent) => {
  if (!enableTransitions()) {
    isDark.value = !isDark.value;
    return;
  }

  const x = event?.clientX ?? window.innerWidth / 2;
  const y = event?.clientY ?? window.innerHeight / 2;
  const radius = Math.hypot(
    Math.max(x, window.innerWidth - x),
    Math.max(y, window.innerHeight - y),
  );
  const clipPath = [
    `circle(0px at ${x}px ${y}px)`,
    `circle(${radius}px at ${x}px ${y}px)`,
  ];

  const root = document.documentElement;
  root.setAttribute("data-theme-transition", "true");

  const transition = (document as any).startViewTransition(async () => {
    isDark.value = !isDark.value;
    await nextTick();
  });

  try {
    await transition.ready;
    root.animate(
      { clipPath: isDark.value ? [...clipPath].reverse() : clipPath },
      {
        duration: 360,
        easing: "cubic-bezier(0.33, 1, 0.68, 1)",
        pseudoElement: isDark.value
          ? "::view-transition-old(root)"
          : "::view-transition-new(root)",
      },
    );
    await transition.finished;
  } finally {
    root.removeAttribute("data-theme-transition");
  }
});
</script>

<template>
  <DefaultTheme.Layout>
    <template #layout-bottom>
      <SiteFooter v-if="frontmatter.footer !== false" />
    </template>
  </DefaultTheme.Layout>
</template>
