<script setup lang="ts">
import DefaultTheme from "vitepress/theme-without-fonts";
import SiteFooter from "./components/SiteFooter.vue";
</script>

<template>
  <DefaultTheme.Layout>
    <template #layout-bottom>
      <SiteFooter />
    </template>
  </DefaultTheme.Layout>
</template>
