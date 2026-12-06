<script setup lang="ts">
import { computed } from "vue";
import { useData } from "vitepress";
import { mergeSchema, objectProperties, schemaLabel } from "../lib/openapi";

const { lang } = useData();
const isZh = computed(() => lang.value.startsWith("zh"));

const props = withDefaults(
  defineProps<{
    spec: any;
    schema: any;
    name: string;
    required?: boolean;
    depth?: number;
  }>(),
  { required: false, depth: 0 },
);

const resolved = computed(() => mergeSchema(props.spec, props.schema));
const label = computed(() => schemaLabel(props.spec, props.schema));
const description = computed(
  () => resolved.value.description ?? props.schema?.description,
);
const properties = computed(() => objectProperties(props.spec, props.schema));
const isArray = computed(() => resolved.value.type === "array");
const itemProperties = computed(() =>
  isArray.value && resolved.value.items
    ? objectProperties(props.spec, resolved.value.items)
    : {},
);
const children = computed(() =>
  Object.keys(properties.value).length
    ? properties.value
    : itemProperties.value,
);
const requiredChildren = computed(() => {
  const source = Object.keys(properties.value).length
    ? resolved.value
    : resolved.value.items
      ? mergeSchema(props.spec, resolved.value.items)
      : {};
  return new Set<string>(source.required ?? []);
});
</script>

<template>
  <div class="schema-node" :class="{ nested: depth > 0 }">
    <div class="schema-row">
      <code class="schema-name">{{ name }}</code>
      <span v-if="required" class="schema-required">{{
        isZh ? "必填" : "required"
      }}</span>
      <span class="schema-type">{{ label }}</span>
    </div>
    <p v-if="description" class="schema-desc">
      {{ description }}
    </p>
    <details v-if="Object.keys(children).length" class="schema-children">
      <summary>
        {{
          isArray
            ? isZh
              ? "数组项字段"
              : "Array item fields"
            : isZh
              ? "字段"
              : "Fields"
        }}
        ({{ Object.keys(children).length }})
      </summary>
      <SchemaNode
        v-for="(child, childName) in children"
        :key="childName"
        :name="childName"
        :schema="child"
        :spec="spec"
        :required="requiredChildren.has(childName)"
        :depth="depth + 1"
      />
    </details>
  </div>
</template>

<style scoped>
.schema-node {
  padding: 0.4rem 0;
  border-bottom: 1px solid var(--color-line-soft);
}

.schema-node:last-child {
  border-bottom: 0;
}

.schema-node.nested {
  margin-left: 0.85rem;
  padding-left: 0.75rem;
  border-left: 1px solid var(--color-line-soft);
}

.schema-row {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.45rem;
}

.schema-name {
  color: var(--color-base-content);
  font-family: var(--font-mono);
  font-size: 0.75rem;
  font-weight: 500;
}

.schema-type {
  color: var(--color-faint);
  font-family: var(--font-mono);
  font-size: 0.6875rem;
}

.schema-required {
  color: var(--color-primary);
  font-size: 0.625rem;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.schema-desc {
  margin: 0.2rem 0 0;
  color: var(--color-dim);
  font-size: 0.8125rem;
  line-height: 1.5;
}

.schema-children {
  margin-top: 0.35rem;
}

.schema-children summary {
  color: var(--color-faint);
  font-size: 0.6875rem;
  font-weight: 600;
  cursor: pointer;
}

.schema-children summary:hover {
  color: var(--color-dim);
}
</style>
