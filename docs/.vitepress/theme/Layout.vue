<script setup lang="ts">
import { useData } from "vitepress";
import DefaultTheme from "vitepress/theme-without-fonts";
import SiteFooter from "./components/SiteFooter.vue";

const { frontmatter } = useData();
</script>

<template>
  <DefaultTheme.Layout>
    <template #layout-bottom>
      <SiteFooter v-if="frontmatter.footer !== false" />
    </template>
  </DefaultTheme.Layout>
</template>
