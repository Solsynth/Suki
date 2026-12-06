<script setup lang="ts">
import { computed } from "vue";
import { useData } from "vitepress";
import { mergeSchema, objectProperties } from "../lib/openapi";
import SchemaNode from "./SchemaNode.vue";

const { lang } = useData();
const isZh = computed(() => lang.value.startsWith("zh"));

const props = defineProps<{
  spec: any;
  schema: any;
}>();

const resolved = computed(() => mergeSchema(props.spec, props.schema));
const properties = computed(() => objectProperties(props.spec, props.schema));
const required = computed(() => new Set<string>(resolved.value.required ?? []));
</script>

<template>
  <div class="schema-tree">
    <p v-if="resolved.description" class="schema-tree-desc">
      {{ resolved.description }}
    </p>
    <SchemaNode
      v-for="(property, name) in properties"
      :key="name"
      :name="String(name)"
      :schema="property"
      :spec="spec"
      :required="required.has(String(name))"
    />
    <p v-if="!Object.keys(properties).length" class="schema-empty">
      {{ isZh ? "没有记录字段。" : "No documented fields." }}
    </p>
  </div>
</template>

<style scoped>
.schema-tree-desc {
  margin: 0 0 0.5rem;
  color: var(--color-dim);
  font-size: 0.8125rem;
  line-height: 1.55;
}

.schema-empty {
  margin: 0;
  color: var(--color-faint);
  font-size: 0.8125rem;
}
</style>
