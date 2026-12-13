<script setup lang="ts">
import {
  computed,
  inject,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
} from "vue";
import { useData, withBase } from "vitepress";
import {
  exampleBody,
  isFormContentType,
  isJsonContentType,
  mergeSchema,
  objectProperties,
  parameterSchema,
  resolveRef,
} from "../lib/openapi";
import SchemaTree from "./SchemaTree.vue";

interface Operation {
  id: string;
  method: string;
  path: string;
  summary: string;
  description: string;
  tags: string[];
  parameters: any[];
  requestBody: any | null;
  responses: Record<string, any>;
  security: any[] | null;
  deprecated: boolean;
}

interface ResponseResult {
  status?: number;
  statusText?: string;
  ok?: boolean;
  duration: number;
  headers?: Record<string, string>;
  body?: string;
  error?: string;
  url: string;
  size?: number;
}

const HTTP_METHODS = [
  "get",
  "post",
  "put",
  "patch",
  "delete",
  "head",
  "options",
];
const PARAM_GROUPS = ["path", "query", "header", "cookie"] as const;

const { lang, isDark } = useData();
const locale = computed(() => (lang.value.startsWith("zh") ? "zh" : "en"));
const isZh = computed(() => locale.value === "zh");
const otherLocale = computed(() => (isZh.value ? "en" : "zh"));
const homeHref = computed(() => withBase(`/${locale.value}/`));
const docsHref = computed(() =>
  withBase(`/${locale.value}/solar-network/apis/`),
);
const errorCodesHref = computed(() =>
  withBase(`/${locale.value}/solar-network/apis/error-codes`),
);
const switchLocaleHref = computed(() =>
  withBase(`/${otherLocale.value}/solar-network/apis/playground`),
);

const toggleAppearance = inject<(event?: MouseEvent) => void>(
  "toggle-appearance",
  () => {
    isDark.value = !isDark.value;
  },
);

function toggleTheme(event: MouseEvent) {
  toggleAppearance(event);
}

const copy = computed(() =>
  isZh.value
    ? {
        home: "首页",
        docs: "文档",
        errorCodes: "错误码",
        switchLang: "EN",
        switchTheme: "切换主题",
        kicker: "Solar Network API",
        title: "调试台",
        response: "响应",
        download: "OpenAPI JSON",
        loading: "正在载入 OpenAPI 文档…",
        loadErrorTitle: "无法载入 API 文档。",
        downloadInstead: "改为下载文档",
        searchPlaceholder: "搜索接口",
        searchLabel: "搜索接口",
        servicesLabel: "服务",
        endpoints: "个接口",
        matching: "匹配",
        showMore: "显示更多",
        railEmpty: "没有匹配的接口。试试其他服务或更短的搜索词。",
        tryIt: "连接与鉴权",
        reset: "重置",
        server: "服务器",
        noServer: "规范中没有服务器",
        bearerToken: "Bearer 令牌",
        tokenPlaceholder: "粘贴访问令牌",
        show: "显示",
        hide: "隐藏",
        tokenHint: "仅保存在此浏览器中。公开路由不需要令牌。",
        parameters: "参数",
        required: "必填",
        requestBody: "请求体",
        contentType: "内容类型",
        resetExample: "重置示例",
        schema: "Schema",
        sendRequest: "发送请求",
        sending: "发送中…",
        fillPath: "请填写",
        fixJson: "请先修正 JSON 请求体。",
        requestHint: "请求将从此浏览器直接发往网关。",
        restrictedTitle: "受限接口",
        restrictedHint:
          "此路由会检查管理员或服务权限。调试台发送的是你本人的 Bearer 令牌，因此即使已登录，请求也可能返回 403。",
        adminEndpoints: "管理员与内部接口",
        emptyResponse: "发送请求后，响应会显示在这里。",
        copyBody: "复制响应体",
        copied: "已复制",
        body: "响应体",
        headers: "响应头",
        emptyBody: "（空响应体）",
        deprecated: "已弃用",
        chooseEndpoint: "选择一个接口",
        chooseEndpointDesc: "选择一个服务、搜索路径，或从列表打开。",
        documentDescribes: "文档包含",
        documentOperations: "个操作。",
        corsHint: "如果这是 CORS 错误，说明网关没有允许当前来源。",
      }
    : {
        home: "Home",
        docs: "Docs",
        errorCodes: "Error codes",
        switchLang: "中文",
        switchTheme: "Toggle appearance",
        kicker: "Solar Network API",
        title: "Playground",
        response: "Response",
        download: "OpenAPI JSON",
        loading: "Loading the OpenAPI document…",
        loadErrorTitle: "Could not load the API document.",
        downloadInstead: "Download it instead",
        searchPlaceholder: "Search endpoints",
        searchLabel: "Search endpoints",
        servicesLabel: "Services",
        endpoints: "endpoints",
        matching: "matching",
        showMore: "Show more",
        railEmpty:
          "No endpoint matches. Try another service or a shorter query.",
        tryIt: "Connection & Auth",
        reset: "Reset",
        server: "Server",
        noServer: "No server in spec",
        bearerToken: "Bearer token",
        tokenPlaceholder: "Paste an access token",
        show: "Show",
        hide: "Hide",
        tokenHint:
          "Stored in this browser only. Public routes work without one.",
        parameters: "Parameters",
        required: "required",
        requestBody: "Request body",
        contentType: "Content type",
        resetExample: "Reset example",
        schema: "Schema",
        sendRequest: "Send request",
        sending: "Sending…",
        fillPath: "Fill",
        fixJson: "Fix the JSON body first.",
        requestHint: "The request goes from this browser to the gateway.",
        restrictedTitle: "Restricted endpoint",
        restrictedHint:
          "This route checks an admin or service permission. The playground sends your own bearer token, so the request may return 403 even when you are signed in.",
        adminEndpoints: "Admin and internal",
        emptyResponse: "Send a request to see the response here.",
        copyBody: "Copy body",
        copied: "Copied",
        body: "Body",
        headers: "Headers",
        emptyBody: "(empty body)",
        deprecated: "Deprecated",
        chooseEndpoint: "Choose an endpoint",
        chooseEndpointDesc:
          "Pick a service, search for a path, or open one from the list.",
        documentDescribes: "The document describes",
        documentOperations: "operations.",
        corsHint:
          "If this is a CORS error, the gateway did not allow this origin.",
      },
);

const serviceLabels = computed<Record<string, string>>(() =>
  isZh.value
    ? {
        Stargate: "账号",
        Sphere: "社交",
        Messager: "消息",
        Pulsar: "媒体",
        Metoer: "通知",
        DysonFS: "文件服务",
        Blade: "网关",
        Valve: "工作区",
        Ideask: "看板",
        Flywheel: "云同步",
        Persona: "AI 智能体",
        Express: "Solsynth Express",
        ElecPostal: "邮件",
      }
    : {
        Stargate: "Accounts",
        Sphere: "Social",
        Messager: "Messaging",
        Pulsar: "Media",
        Metoer: "Notifications",
        DysonFS: "File Service",
        Blade: "Gateway",
        Valve: "Workspaces",
        Ideask: "Boards",
        Flywheel: "Cloud Sync",
        Persona: "AI",
        Express: "Solsynth Express",
        ElecPostal: "Mail",
      },
);

const SERVICE_ORDER = [
  "Stargate",
  "Sphere",
  "Messager",
  "Pulsar",
  "Metoer",
  "DysonFS",
  "Blade",
  "Valve",
  "Ideask",
  "Flywheel",
  "Persona",
  "Express",
  "ElecPostal",
];

function serviceLabel(tag: string): string {
  return serviceLabels.value[tag] ?? tag;
}

function onServiceChange(event: Event) {
  const tag = (event.target as HTMLSelectElement).value;
  if (tag) selectTag(tag);
}

const spec = ref<any>(null);
const loading = ref(true);
const loadError = ref("");
const query = ref("");
const activeTag = ref("");
const visibleCount = ref(120);
const adminOpen = ref(false);
const selected = ref<Operation | null>(null);

const token = ref("");
const showToken = ref(false);
const server = ref("");
const paramValues = reactive<Record<string, Record<string, string>>>({
  path: {},
  query: {},
  header: {},
  cookie: {},
});
const bodyText = ref("");
const contentType = ref("");
const formValues = reactive<Record<string, string>>({});

const sending = ref(false);
const response = ref<ResponseResult | null>(null);
const responseTab = ref<"body" | "headers">("body");
const copied = ref(false);
const railRef = ref<HTMLElement | null>(null);
let controller: AbortController | null = null;

const servers = computed<any[]>(() => spec.value?.servers ?? []);

const operations = computed<Operation[]>(() => {
  if (!spec.value) return [];
  const list: Operation[] = [];
  for (const [path, methods] of Object.entries(spec.value.paths ?? {})) {
    for (const [method, raw] of Object.entries(methods as any)) {
      if (!HTTP_METHODS.includes(method)) continue;
      const operation = raw as any;
      list.push({
        id:
          operation.operationId ??
          `${method.toUpperCase()}_${path.replace(/[^a-zA-Z0-9]+/g, "_")}`,
        method: method.toUpperCase(),
        path,
        summary:
          operation.summary ??
          operation.operationId ??
          `${method.toUpperCase()} ${path}`,
        description: operation.description ?? "",
        tags: operation.tags?.length ? [...operation.tags] : ["Other"],
        parameters: (operation.parameters ?? []).map((parameter: any) =>
          resolveRef(spec.value, parameter),
        ),
        requestBody: operation.requestBody
          ? resolveRef(spec.value, operation.requestBody)
          : null,
        responses: operation.responses ?? {},
        security: operation.security ?? spec.value.security ?? null,
        deprecated: Boolean(operation.deprecated),
      });
    }
  }
  return list.sort(
    (a, b) => a.path.localeCompare(b.path) || a.method.localeCompare(b.method),
  );
});

const tags = computed(() => {
  const declared = (spec.value?.tags ?? []).map((tag: any) => tag.name);
  const present = [
    ...new Set(operations.value.flatMap((operation) => operation.tags)),
  ];
  const rank = new Map(SERVICE_ORDER.map((name, index) => [name, index]));
  return present.sort((a, b) => {
    const rankA = rank.get(a) ?? Number.MAX_SAFE_INTEGER;
    const rankB = rank.get(b) ?? Number.MAX_SAFE_INTEGER;
    if (rankA !== rankB) return rankA - rankB;
    const indexA = declared.indexOf(a);
    const indexB = declared.indexOf(b);
    if (indexA !== -1 || indexB !== -1) {
      return (indexA === -1 ? 999 : indexA) - (indexB === -1 ? 999 : indexB);
    }
    return a.localeCompare(b);
  });
});

const tagCounts = computed(() => {
  const counts: Record<string, number> = {};
  for (const operation of operations.value) {
    for (const tag of operation.tags) {
      counts[tag] = (counts[tag] ?? 0) + 1;
    }
  }
  return counts;
});

const filteredOperations = computed(() => {
  const needle = query.value.trim().toLowerCase();
  if (!needle) {
    return operations.value.filter((operation) =>
      operation.tags.includes(activeTag.value),
    );
  }
  return operations.value.filter((operation) => {
    const haystack =
      `${operation.method} ${operation.path} ${operation.summary} ${operation.id} ${operation.tags.join(" ")}`.toLowerCase();
    return haystack.includes(needle);
  });
});

const RESTRICTED_SEGMENTS = new Set([
  "admin",
  "private",
  "internal",
  "console",
  "management",
  "manage",
]);

function isRestrictedOperation(operation: Operation): boolean {
  return operation.path
    .split("/")
    .some((segment) => RESTRICTED_SEGMENTS.has(segment));
}

const restrictedOperations = computed(() =>
  filteredOperations.value.filter(isRestrictedOperation),
);

const primaryOperations = computed(() =>
  filteredOperations.value.filter(
    (operation) => !isRestrictedOperation(operation),
  ),
);

const showRestrictedGroup = computed(
  () => !query.value.trim() && restrictedOperations.value.length > 0,
);

const visibleOperations = computed(() =>
  (showRestrictedGroup.value
    ? primaryOperations.value
    : filteredOperations.value
  ).slice(0, visibleCount.value),
);

const hasMore = computed(() => {
  const list = showRestrictedGroup.value
    ? primaryOperations.value
    : filteredOperations.value;
  return list.length > visibleCount.value;
});

const selectedRestricted = computed(() =>
  selected.value ? isRestrictedOperation(selected.value) : false,
);

const groupedParams = computed(() => {
  const groups: Record<string, any[]> = {
    path: [],
    query: [],
    header: [],
    cookie: [],
  };
  for (const parameter of selected.value?.parameters ?? []) {
    const group = PARAM_GROUPS.includes(parameter.in) ? parameter.in : "query";
    if (
      group === "header" &&
      String(parameter.name).toLowerCase() === "authorization"
    ) {
      continue;
    }
    groups[group].push(parameter);
  }
  return groups;
});

const hasParameters = computed(() =>
  Object.values(groupedParams.value).some((group) => group.length),
);

const bodyContent = computed(() => selected.value?.requestBody?.content ?? {});
const bodyTypes = computed(() => Object.keys(bodyContent.value));
const bodySchema = computed(
  () => bodyContent.value[contentType.value]?.schema ?? null,
);
const bodyIsJson = computed(() => isJsonContentType(contentType.value));
const bodyIsForm = computed(() => isFormContentType(contentType.value));
const bodyIsText = computed(
  () => Boolean(contentType.value) && !bodyIsJson.value && !bodyIsForm.value,
);

const bodyJsonError = computed(() => {
  if (!bodyIsJson.value || !bodyText.value.trim()) return "";
  try {
    JSON.parse(bodyText.value);
    return "";
  } catch (error: any) {
    return error?.message ?? "Invalid JSON";
  }
});

const missingPathParams = computed(() =>
  groupedParams.value.path
    .filter(
      (parameter) =>
        parameter.required && !paramValues.path[parameter.name]?.trim(),
    )
    .map((parameter) => parameter.name),
);

const canSend = computed(
  () =>
    Boolean(selected.value) &&
    !sending.value &&
    !missingPathParams.value.length &&
    !bodyJsonError.value,
);

const statusTone = computed(() => {
  const status = response.value?.status;
  if (!status) return "error";
  if (status < 300) return "success";
  if (status < 400) return "info";
  if (status < 500) return "warning";
  return "error";
});

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

function highlightJson(value: string): string {
  return escapeHtml(value).replace(
    /("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d*)?(?:[eE][+-]?\d+)?)/g,
    (match) => {
      let tone = "json-number";
      if (match.startsWith('"')) {
        tone = /:\s*$/.test(match) ? "json-key" : "json-string";
      } else if (/^(true|false)$/.test(match)) {
        tone = "json-boolean";
      } else if (match === "null") {
        tone = "json-null";
      }
      return `<span class="${tone}">${match}</span>`;
    },
  );
}

const highlightedBody = computed(() =>
  response.value?.body ? highlightJson(response.value.body) : "",
);

function paramEnum(parameter: any): any[] | null {
  const schema = parameterSchema(spec.value, parameter);
  return Array.isArray(schema.enum) ? schema.enum : null;
}

function paramPlaceholder(parameter: any): string {
  const schema = parameterSchema(spec.value, parameter);
  if (parameter.in === "path") return parameter.name;
  if (schema.example !== undefined) return String(schema.example);
  if (schema.type === "integer" || schema.type === "number") return "0";
  if (schema.type === "boolean") return "true / false";
  return "value";
}

function clearForm() {
  for (const key of Object.keys(formValues)) {
    delete formValues[key];
  }
}

function initialiseParams(operation: Operation) {
  for (const group of PARAM_GROUPS) {
    paramValues[group] = {};
  }
  for (const parameter of operation.parameters) {
    const group = PARAM_GROUPS.includes(parameter.in) ? parameter.in : "query";
    paramValues[group][parameter.name] = "";
  }
}

function initialiseForm(schema: any) {
  clearForm();
  const properties = objectProperties(spec.value, schema);
  const entries = Object.entries(properties).slice(0, 24);
  for (const [name, property] of entries) {
    const resolved = mergeSchema(spec.value, property);
    formValues[name] =
      resolved.example !== undefined ? String(resolved.example) : "";
  }
}

function initialiseBody(operation: Operation) {
  clearForm();
  bodyText.value = "";
  const content = operation.requestBody?.content ?? {};
  const types = Object.keys(content);
  contentType.value = types.includes("application/json")
    ? "application/json"
    : (types[0] ?? "");

  if (!contentType.value) return;

  if (isJsonContentType(contentType.value)) {
    bodyText.value = exampleBody(spec.value, content[contentType.value]);
  } else if (isFormContentType(contentType.value)) {
    initialiseForm(content[contentType.value]?.schema);
  }
}

function selectOperation(
  operation: Operation,
  options: { updateUrl?: boolean; tag?: string } = {},
) {
  selected.value = operation;
  activeTag.value = options.tag ?? operation.tags[0] ?? "";
  initialiseParams(operation);
  initialiseBody(operation);
  response.value = null;
  responseTab.value = "body";

  if (options.updateUrl !== false && typeof window !== "undefined") {
    const url = new URL(window.location.href);
    url.searchParams.set("op", operation.id);
    url.searchParams.set("tag", activeTag.value);
    window.history.replaceState({}, "", url);
  }

  if (isRestrictedOperation(operation)) {
    adminOpen.value = true;
  }

  ensureSelectedVisible();
  scrollActiveIntoView();
}

function ensureSelectedVisible() {
  const operation = selected.value;
  if (!operation) return;
  if (isRestrictedOperation(operation) && !query.value.trim()) {
    adminOpen.value = true;
    return;
  }
  const index = filteredOperations.value.findIndex(
    (entry) => entry.id === operation.id,
  );
  if (index >= visibleCount.value) {
    visibleCount.value = index + 20;
  }
}

function scrollActiveIntoView() {
  nextTick(() => {
    const rail = railRef.value;
    if (!rail) return;
    const active = rail.querySelector<HTMLElement>(".endpoint.active");
    if (!active) return;

    // Scroll the rail itself; scrollIntoView would also pull the page down on
    // first load, which is exactly where the reader does not want to start.
    const railRect = rail.getBoundingClientRect();
    const activeRect = active.getBoundingClientRect();
    if (activeRect.top < railRect.top) {
      rail.scrollTop -= railRect.top - activeRect.top + 8;
    } else if (activeRect.bottom > railRect.bottom) {
      rail.scrollTop += activeRect.bottom - railRect.bottom + 8;
    }
  });
}

function selectTag(tag: string) {
  activeTag.value = tag;
  query.value = "";
  visibleCount.value = 120;
  adminOpen.value = false;
  const first = operations.value.find((operation) =>
    operation.tags.includes(tag),
  );
  if (first) {
    selectOperation(first, { tag });
  }
}

function resetRequest() {
  if (!selected.value) return;
  initialiseParams(selected.value);
  initialiseBody(selected.value);
  response.value = null;
}

function resetBody() {
  if (!selected.value) return;
  initialiseBody(selected.value);
}

function onContentTypeChange() {
  if (!contentType.value) return;
  if (isJsonContentType(contentType.value)) {
    bodyText.value = exampleBody(
      spec.value,
      bodyContent.value[contentType.value],
    );
  } else if (isFormContentType(contentType.value)) {
    initialiseForm(bodyContent.value[contentType.value]?.schema);
  } else {
    bodyText.value = "";
  }
}

function buildUrl(): string {
  if (!selected.value) return "";
  let url = (server.value || servers.value[0]?.url || "").replace(/\/+$/, "");
  let path = selected.value.path;

  for (const parameter of groupedParams.value.path) {
    const value = paramValues.path[parameter.name] ?? "";
    path = path.split(`{${parameter.name}}`).join(encodeURIComponent(value));
  }

  url += path;

  const search = new URLSearchParams();
  for (const parameter of groupedParams.value.query) {
    const value = paramValues.query[parameter.name];
    if (value !== undefined && value !== "") {
      search.append(parameter.name, value);
    }
  }
  const queryString = search.toString();
  if (queryString) {
    url += (url.includes("?") ? "&" : "?") + queryString;
  }
  return url;
}

function requestHeaders(): Record<string, string> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (token.value.trim()) {
    headers.Authorization = `Bearer ${token.value.trim()}`;
  }
  for (const parameter of groupedParams.value.header) {
    const value = paramValues.header[parameter.name];
    if (value) headers[parameter.name] = value;
  }
  const cookies = groupedParams.value.cookie
    .filter((parameter) => paramValues.cookie[parameter.name])
    .map(
      (parameter) =>
        `${parameter.name}=${encodeURIComponent(paramValues.cookie[parameter.name])}`,
    );
  if (cookies.length) headers.Cookie = cookies.join("; ");
  return headers;
}

function requestBody(): BodyInit | undefined {
  if (!selected.value) return undefined;
  if (["GET", "HEAD"].includes(selected.value.method)) return undefined;
  if (!contentType.value) return undefined;

  if (bodyIsJson.value) {
    return bodyText.value || undefined;
  }

  if (bodyIsForm.value) {
    if (contentType.value.includes("multipart")) {
      const form = new FormData();
      for (const [name, value] of Object.entries(formValues)) {
        if (value) form.append(name, value);
      }
      return form;
    }
    const search = new URLSearchParams();
    for (const [name, value] of Object.entries(formValues)) {
      if (value) search.append(name, value);
    }
    return search;
  }

  return bodyText.value || undefined;
}

async function send() {
  if (!selected.value || !canSend.value) return;

  controller?.abort();
  controller = new AbortController();
  sending.value = true;
  response.value = null;
  const started = performance.now();
  const requestUrl = buildUrl();

  try {
    const headers = requestHeaders();
    const body = requestBody();
    if (body && contentType.value) {
      headers["Content-Type"] = contentType.value;
    }

    const result = await fetch(requestUrl, {
      method: selected.value.method,
      headers,
      body,
      signal: controller.signal,
    });

    const text = await result.text();
    let pretty = text;
    try {
      pretty = JSON.stringify(JSON.parse(text), null, 2);
    } catch {
      // A non-JSON body is already readable as text.
    }

    const responseHeaders: Record<string, string> = {};
    result.headers.forEach((value, key) => {
      responseHeaders[key] = value;
    });

    response.value = {
      status: result.status,
      statusText: result.statusText,
      ok: result.ok,
      duration: Math.round(performance.now() - started),
      headers: responseHeaders,
      body: pretty,
      url: requestUrl,
      size: text.length,
    };
  } catch (error: any) {
    if (error?.name === "AbortError") return;
    response.value = {
      duration: Math.round(performance.now() - started),
      error: error?.message ?? "Request failed",
      url: requestUrl,
    };
  } finally {
    sending.value = false;
  }
}

async function copyResponse() {
  if (!response.value?.body) return;
  try {
    await navigator.clipboard.writeText(response.value.body);
    copied.value = true;
    window.setTimeout(() => {
      copied.value = false;
    }, 1500);
  } catch {
    // Clipboard permission is optional.
  }
}

function initialise() {
  const list = operations.value;
  if (!list.length) return;

  const preferred =
    list.find(
      (operation) =>
        operation.method === "GET" &&
        operation.path === "/stargate/auth/providers",
    ) ??
    list.find(
      (operation) =>
        operation.method === "GET" &&
        operation.path === "/stargate/accounts/me",
    ) ??
    list.find((operation) => operation.tags.includes("Stargate")) ??
    list[0];

  if (typeof window === "undefined") {
    selectOperation(preferred, { updateUrl: false });
    return;
  }

  const url = new URL(window.location.href);
  const operationId = url.searchParams.get("op");
  const tagParam = url.searchParams.get("tag");
  const fromUrl = operationId
    ? list.find((operation) => operation.id === operationId)
    : null;
  const target = fromUrl ?? preferred;
  const tag =
    fromUrl && tagParam && target.tags.includes(tagParam)
      ? tagParam
      : target.tags[0];

  selectOperation(target, { updateUrl: false, tag });
  server.value = servers.value[0]?.url ?? "";
}

async function loadSpec() {
  loading.value = true;
  loadError.value = "";
  try {
    const result = await fetch(withBase("/openapi.json"), {
      headers: { Accept: "application/json" },
    });
    if (!result.ok) {
      throw new Error(`${result.status} ${result.statusText}`);
    }
    spec.value = await result.json();
    initialise();
  } catch (error: any) {
    loadError.value = error?.message ?? "Unknown error";
  } finally {
    loading.value = false;
    scrollActiveIntoView();
  }
}

watch(query, () => {
  visibleCount.value = 120;
  nextTick(() => {
    ensureSelectedVisible();
    scrollActiveIntoView();
  });
});

watch(token, (value) => {
  if (typeof window !== "undefined") {
    window.localStorage.setItem("suki.apiToken", value);
  }
});

onMounted(() => {
  if (typeof window !== "undefined") {
    token.value = window.localStorage.getItem("suki.apiToken") ?? "";
  }
  loadSpec();
});

onBeforeUnmount(() => {
  controller?.abort();
});
</script>

<template>
  <div class="api">
    <header class="api-topbar">
      <div class="api-topbar-left">
        <a :href="homeHref" class="api-home" :aria-label="copy.home">
          <svg
            class="api-home-arrow"
            viewBox="0 0 20 20"
            fill="none"
            aria-hidden="true"
          >
            <path
              d="M12.5 5 7.5 10l5 5"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
          <svg
            class="api-brand-mark"
            viewBox="0 0 64 64"
            fill="none"
            aria-hidden="true"
          >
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
          <span>{{ copy.home }}</span>
        </a>
        <div class="api-heading">
          <h1 class="api-title">{{ copy.kicker }}</h1>
          <span v-if="spec" class="api-version">v{{ spec.info?.version }}</span>
        </div>
      </div>

      <div class="api-topbar-right">
        <a class="api-top-link" :href="docsHref">
          {{ copy.docs }}
        </a>
        <a class="api-top-link" :href="errorCodesHref">
          {{ copy.errorCodes }}
        </a>
        <a class="api-download" :href="withBase('/openapi.json')" download>
          {{ copy.download }}
        </a>
        <a class="api-top-btn" :href="switchLocaleHref">
          {{ copy.switchLang }}
        </a>
        <button
          type="button"
          class="api-top-btn api-theme-btn"
          :aria-label="copy.switchTheme"
          :title="copy.switchTheme"
          @click="toggleTheme"
        >
          <svg v-if="isDark" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <circle
              cx="12"
              cy="12"
              r="4"
              stroke="currentColor"
              stroke-width="1.8"
            />
            <path
              d="M12 3v2M12 19v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M3 12h2M19 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
            />
          </svg>
          <svg v-else viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <path
              d="M20 14.5A8 8 0 1 1 9.5 4 6.5 6.5 0 0 0 20 14.5Z"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>
    </header>

    <div v-if="loading" class="api-state-wrap">
      <div class="api-loading" aria-live="polite">
        <div class="skeleton skeleton-head" />
        <div class="skeleton skeleton-row" />
        <div class="skeleton skeleton-row" />
        <div class="skeleton skeleton-row short" />
        <p>{{ copy.loading }}</p>
      </div>
    </div>

    <div v-else-if="loadError" class="api-state-wrap">
      <div class="api-error">
        <strong>{{ copy.loadErrorTitle }}</strong>
        {{ loadError }}
        <a :href="withBase('/openapi.json')">{{ copy.downloadInstead }}</a>.
      </div>
    </div>

    <div v-else class="api-workspace">
      <aside class="api-rail">
        <div class="rail-controls">
          <div class="rail-search">
            <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <circle
                cx="11"
                cy="11"
                r="6.5"
                stroke="currentColor"
                stroke-width="1.8"
              />
              <path
                d="m16 16 4 4"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
              />
            </svg>
            <input
              v-model="query"
              type="search"
              :placeholder="copy.searchPlaceholder"
              :aria-label="copy.searchLabel"
              spellcheck="false"
            />
          </div>

          <label class="service-select">
            <select
              :value="activeTag"
              :aria-label="copy.servicesLabel"
              @change="onServiceChange"
            >
              <option v-for="tag in tags" :key="tag" :value="tag">
                {{ serviceLabel(tag) }} · {{ tagCounts[tag] }}
              </option>
            </select>
            <svg
              class="service-select-chevron"
              viewBox="0 0 20 20"
              fill="none"
              aria-hidden="true"
            >
              <path
                d="m6 8 4 4 4-4"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </label>

          <div class="rail-summary">
            <span>{{ filteredOperations.length }} {{ copy.endpoints }}</span>
            <span v-if="query">{{ copy.matching }} “{{ query }}”</span>
          </div>
        </div>

        <div ref="railRef" class="endpoint-scroll">
          <ul class="endpoint-list">
            <li v-for="operation in visibleOperations" :key="operation.id">
              <button
                type="button"
                class="endpoint"
                :class="{ active: selected?.id === operation.id }"
                :aria-current="
                  selected?.id === operation.id ? 'true' : undefined
                "
                @click="selectOperation(operation)"
              >
                <span
                  class="method"
                  :class="`method-${operation.method.toLowerCase()}`"
                >
                  {{ operation.method }}
                </span>
                <span class="endpoint-body">
                  <span class="endpoint-path">{{ operation.path }}</span>
                  <span class="endpoint-summary">{{ operation.summary }}</span>
                </span>
              </button>
            </li>
          </ul>

          <button
            v-if="hasMore"
            type="button"
            class="show-more"
            @click="visibleCount += 80"
          >
            {{ copy.showMore }}
          </button>

          <section v-if="showRestrictedGroup" class="restricted-group">
            <button
              type="button"
              class="restricted-toggle"
              :aria-expanded="adminOpen"
              @click="adminOpen = !adminOpen"
            >
              <span class="restricted-label">
                {{ copy.adminEndpoints }}
                <span class="restricted-count">{{
                  restrictedOperations.length
                }}</span>
              </span>
              <svg
                class="restricted-chevron"
                :class="{ open: adminOpen }"
                viewBox="0 0 20 20"
                fill="none"
                aria-hidden="true"
              >
                <path
                  d="m6 8 4 4 4-4"
                  stroke="currentColor"
                  stroke-width="1.8"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            </button>

            <ul v-if="adminOpen" class="endpoint-list restricted-list">
              <li v-for="operation in restrictedOperations" :key="operation.id">
                <button
                  type="button"
                  class="endpoint"
                  :class="{ active: selected?.id === operation.id }"
                  :aria-current="
                    selected?.id === operation.id ? 'true' : undefined
                  "
                  @click="selectOperation(operation)"
                >
                  <span
                    class="method"
                    :class="`method-${operation.method.toLowerCase()}`"
                  >
                    {{ operation.method }}
                  </span>
                  <span class="endpoint-body">
                    <span class="endpoint-path">{{ operation.path }}</span>
                    <span class="endpoint-summary">{{
                      operation.summary
                    }}</span>
                  </span>
                </button>
              </li>
            </ul>
          </section>

          <p v-if="!filteredOperations.length" class="rail-empty">
            {{ copy.railEmpty }}
          </p>
        </div>
      </aside>

      <div v-if="selected" class="api-stage">
        <div :key="selected.id" class="api-request-pane">
          <header class="operation-head">
            <div class="operation-line">
              <span
                class="method lg"
                :class="`method-${selected.method.toLowerCase()}`"
              >
                {{ selected.method }}
              </span>
              <code class="operation-path">{{ selected.path }}</code>
            </div>
            <h2 class="operation-summary">
              {{ selected.summary }}
            </h2>
            <p v-if="selected.description" class="operation-desc">
              {{ selected.description }}
            </p>
            <div v-if="selected.deprecated" class="operation-meta">
              <span class="chip-deprecated">{{ copy.deprecated }}</span>
            </div>
          </header>

          <div v-if="selectedRestricted" class="restricted-banner" role="note">
            <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
              <rect
                x="5"
                y="10"
                width="14"
                height="10"
                rx="3"
                stroke="currentColor"
                stroke-width="1.7"
              />
              <path
                d="M8.5 10V7.5a3.5 3.5 0 1 1 7 0V10"
                stroke="currentColor"
                stroke-width="1.7"
                stroke-linecap="round"
              />
            </svg>
            <div>
              <span class="restricted-banner-title">{{
                copy.restrictedTitle
              }}</span>
              <span class="restricted-banner-hint">{{
                copy.restrictedHint
              }}</span>
            </div>
          </div>

          <div class="send-bar">
            <button
              type="button"
              class="send"
              :disabled="!canSend"
              @click="send"
            >
              {{ sending ? copy.sending : copy.sendRequest }}
            </button>
            <button type="button" class="quiet" @click="resetRequest">
              {{ copy.reset }}
            </button>
            <span v-if="missingPathParams.length" class="hint warning">
              {{ copy.fillPath }} {{ missingPathParams.join(", ") }}.
            </span>
            <span v-else-if="bodyJsonError" class="hint warning">
              {{ copy.fixJson }}
            </span>
            <span v-else class="hint">{{ copy.requestHint }}</span>
          </div>

          <section class="panel">
            <div class="panel-head">
              <h3>{{ copy.tryIt }}</h3>
            </div>
            <div class="request-grid">
              <label class="field">
                <span class="field-label">{{ copy.server }}</span>
                <select
                  v-if="servers.length > 1"
                  v-model="server"
                  class="input"
                >
                  <option
                    v-for="entry in servers"
                    :key="entry.url"
                    :value="entry.url"
                  >
                    {{ entry.url }}
                  </option>
                </select>
                <code v-else class="server-value">{{
                  server || servers[0]?.url || copy.noServer
                }}</code>
              </label>
              <label class="field grow">
                <span class="field-label">{{ copy.bearerToken }}</span>
                <span class="token-box">
                  <input
                    v-model="token"
                    :type="showToken ? 'text' : 'password'"
                    class="input"
                    :placeholder="copy.tokenPlaceholder"
                    autocomplete="off"
                    spellcheck="false"
                  />
                  <button
                    type="button"
                    class="token-toggle"
                    @click="showToken = !showToken"
                  >
                    {{ showToken ? copy.hide : copy.show }}
                  </button>
                </span>
                <span class="field-hint">{{ copy.tokenHint }}</span>
              </label>
            </div>
          </section>

          <section v-if="hasParameters" class="panel">
            <h3>{{ copy.parameters }}</h3>
            <div v-for="group in PARAM_GROUPS" :key="group">
              <template v-if="groupedParams[group].length">
                <h4 class="param-group-title">
                  {{ group }}
                </h4>
                <div class="param-grid">
                  <label
                    v-for="parameter in groupedParams[group]"
                    :key="`${group}-${parameter.name}`"
                    class="field"
                  >
                    <span class="field-label">
                      {{ parameter.name }}
                      <span v-if="parameter.required" class="required">{{
                        copy.required
                      }}</span>
                    </span>
                    <select
                      v-if="paramEnum(parameter)"
                      v-model="paramValues[group][parameter.name]"
                      class="input"
                    >
                      <option value="">—</option>
                      <option
                        v-for="value in paramEnum(parameter)"
                        :key="String(value)"
                        :value="String(value)"
                      >
                        {{ value }}
                      </option>
                    </select>
                    <input
                      v-else
                      v-model="paramValues[group][parameter.name]"
                      class="input"
                      :placeholder="paramPlaceholder(parameter)"
                      spellcheck="false"
                    />
                    <span v-if="parameter.description" class="field-hint">
                      {{ parameter.description }}
                    </span>
                  </label>
                </div>
              </template>
            </div>
          </section>

          <section v-if="selected.requestBody" class="panel">
            <h3>{{ copy.requestBody }}</h3>
            <div v-if="bodyTypes.length > 1" class="field body-type-field">
              <span class="field-label">{{ copy.contentType }}</span>
              <select
                v-model="contentType"
                class="input"
                @change="onContentTypeChange"
              >
                <option v-for="type in bodyTypes" :key="type" :value="type">
                  {{ type }}
                </option>
              </select>
            </div>

            <div v-if="bodyIsJson || bodyIsText" class="body-editor">
              <textarea
                v-model="bodyText"
                class="textarea"
                rows="12"
                spellcheck="false"
                :placeholder="bodyIsJson ? '{}' : 'Request body'"
              ></textarea>
              <div class="body-actions">
                <span v-if="bodyJsonError" class="hint error">{{
                  bodyJsonError
                }}</span>
                <span v-else class="hint">{{
                  bodyIsJson ? "JSON" : contentType
                }}</span>
                <button type="button" class="quiet" @click="resetBody">
                  {{ copy.resetExample }}
                </button>
              </div>
            </div>

            <div v-else-if="bodyIsForm" class="form-grid">
              <label
                v-for="(value, name) in formValues"
                :key="name"
                class="field"
              >
                <span class="field-label">{{ name }}</span>
                <input
                  v-model="formValues[name]"
                  class="input"
                  :placeholder="String(name)"
                  spellcheck="false"
                />
              </label>
            </div>

            <details v-if="bodySchema" class="schema-details">
              <summary>{{ copy.schema }}</summary>
              <SchemaTree :spec="spec" :schema="bodySchema" />
            </details>
          </section>
        </div>

        <section class="api-response-pane" :aria-label="copy.response">
          <div class="response-pane-head">
            <span class="response-pane-title">{{ copy.response }}</span>
            <template v-if="response">
              <div class="response-status" :class="`tone-${statusTone}`">
                <span class="status-code">{{ response.status ?? "ERR" }}</span>
                <span class="status-text">{{
                  response.statusText || response.error
                }}</span>
              </div>
              <span class="response-duration">{{ response.duration }} ms</span>
              <button
                v-if="response.body"
                type="button"
                class="quiet response-copy"
                @click="copyResponse"
              >
                {{ copied ? copy.copied : copy.copyBody }}
              </button>
            </template>
          </div>

          <div v-if="!response" class="response-empty">
            <p>{{ copy.emptyResponse }}</p>
          </div>

          <div
            v-else
            :key="`${response.url}-${response.duration}`"
            class="response-content"
          >
            <p class="response-url">
              <code>{{ response.url }}</code>
            </p>

            <div v-if="response.error" class="response-error">
              {{ response.error }}
              <span class="response-error-hint">
                {{ copy.corsHint }}
              </span>
            </div>

            <template v-else>
              <div class="response-tabs">
                <button
                  type="button"
                  :class="{ active: responseTab === 'body' }"
                  @click="responseTab = 'body'"
                >
                  {{ copy.body }}
                </button>
                <button
                  type="button"
                  :class="{ active: responseTab === 'headers' }"
                  @click="responseTab = 'headers'"
                >
                  {{ copy.headers }} ({{
                    Object.keys(response.headers || {}).length
                  }})
                </button>
              </div>
              <pre
                v-if="responseTab === 'body'"
                class="response-body"
              ><code v-html="highlightedBody || escapeHtml(copy.emptyBody)"></code></pre>
              <div v-else class="response-headers">
                <div
                  v-for="(value, key) in response.headers"
                  :key="key"
                  class="header-row"
                >
                  <span class="header-key">{{ key }}</span>
                  <span class="header-value">{{ value }}</span>
                </div>
              </div>
            </template>
          </div>
        </section>
      </div>

      <div v-else class="operation-empty-wrap">
        <div class="operation-empty">
          <h2>{{ copy.chooseEndpoint }}</h2>
          <p>
            {{ copy.chooseEndpointDesc }}
            <span v-if="spec"
              >{{ copy.documentDescribes }} {{ operations.length }}
              {{ copy.documentOperations }}</span
            >
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.api {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100dvh;
  overflow: hidden;
  background: var(--surface-ground);
}

.api-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  height: 54px;
  padding: 0 1rem;
  border: 0;
  background: transparent;
  flex-shrink: 0;
}

.api-topbar-left,
.api-topbar-right {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
}

.api-home {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  height: 32px;
  padding: 0 0.7rem 0 0.45rem;
  border: 0;
  border-radius: 9999px;
  background: var(--field-fill);
  color: var(--color-base-content);
  font-size: 0.8125rem;
  font-weight: 700;
  text-decoration: none;
  flex-shrink: 0;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    color var(--duration-fast) var(--ease-out);
}

.api-home:hover {
  background: var(--field-fill-hover);
  color: var(--color-primary);
}

.api-home:active {
  transform: scale(0.97);
}

.api-home-arrow {
  width: 15px;
  height: 15px;
  color: var(--color-faint);
  transition:
    transform var(--duration-base) var(--ease-out),
    color var(--duration-fast) var(--ease-out);
}

.api-home:hover .api-home-arrow {
  color: var(--color-primary);
  transform: translateX(-2px);
}

.api-brand-mark {
  width: 18px;
  height: 18px;
  border-radius: 5px;
  transition: transform var(--duration-base) var(--ease-back);
}

.api-home:hover .api-brand-mark {
  transform: scale(1.08) rotate(-4deg);
}

.api-heading {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
}

.api-title {
  margin: 0;
  color: var(--color-base-content);
  font-size: 0.9375rem;
  font-weight: 800;
  letter-spacing: -0.02em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.api-version {
  padding: 0.1rem 0.4rem;
  border-radius: 9999px;
  background: var(--field-fill);
  color: var(--color-faint);
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  flex-shrink: 0;
}

.api-top-link {
  display: inline-flex;
  align-items: center;
  height: 30px;
  padding: 0 0.55rem;
  border-radius: 9999px;
  color: var(--color-faint);
  font-size: 0.75rem;
  font-weight: 600;
  text-decoration: none;
  white-space: nowrap;
  transition:
    color var(--duration-fast) var(--ease-out),
    background-color var(--duration-fast) var(--ease-out);
}

.api-top-link:hover {
  color: var(--color-base-content);
  background: var(--field-fill);
}

.api-download,
.api-top-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 30px;
  padding: 0 0.65rem;
  border: 0;
  border-radius: 9999px;
  background: var(--field-fill);
  color: var(--color-dim);
  font-family: var(--font-sans);
  font-size: 0.6875rem;
  font-weight: 700;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
  transition:
    color var(--duration-fast) var(--ease-out),
    background-color var(--duration-fast) var(--ease-out);
}

.api-download:hover,
.api-top-btn:hover {
  color: var(--color-primary);
  background: color-mix(in oklab, var(--color-primary) 12%, var(--field-fill));
}

.api-download:active,
.api-top-btn:active,
.api-top-link:active {
  transform: scale(0.96);
}

.api-theme-btn {
  width: 30px;
  padding: 0;
}

.api-theme-btn svg {
  width: 15px;
  height: 15px;
  transition: transform var(--duration-base) var(--ease-back);
}

.api-theme-btn:hover svg {
  transform: rotate(18deg) scale(1.08);
}

.api-state-wrap {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem;
}

.api-workspace {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 310px minmax(0, 1fr);
  gap: 12px;
  padding: 0 12px 12px;
  overflow: hidden;
}

.api-rail {
  display: flex;
  flex-direction: column;
  min-height: 0;
  border: 0;
  background: transparent;
}

.rail-controls {
  padding: 0.85rem 0.85rem 0.4rem;
  flex-shrink: 0;
}

.endpoint-scroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 0 0.5rem 1.5rem 0.85rem;
  scrollbar-width: thin;
}

.rail-search {
  position: relative;
  display: flex;
  align-items: center;
}

.rail-search svg {
  position: absolute;
  left: 10px;
  width: 15px;
  height: 15px;
  color: var(--color-faint);
  pointer-events: none;
}

.rail-search input {
  width: 100%;
  height: 40px;
  padding: 0 0.7rem 0 2rem;
  border: 0;
  border-radius: var(--radius-chip);
  background: var(--field-fill);
  color: var(--color-base-content);
  font-family: var(--font-sans);
  font-size: 0.8125rem;
  outline: none;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    box-shadow var(--duration-fast) var(--ease-out);
}

.rail-search input:hover {
  background: var(--field-fill-hover);
}

.rail-search input:focus {
  background: var(--field-fill-hover);
  box-shadow: inset 0 0 0 2px var(--color-primary);
}

.rail-search input::placeholder {
  color: var(--color-faint);
}

.service-select {
  position: relative;
  display: flex;
  align-items: center;
  margin: 0.75rem 0;
}

.service-select select {
  appearance: none;
  width: 100%;
  height: 36px;
  padding: 0 2rem 0 0.7rem;
  border: 0;
  border-radius: var(--radius-chip);
  background: var(--field-fill);
  color: var(--color-base-content);
  font-family: var(--font-sans);
  font-size: 0.8125rem;
  font-weight: 600;
  outline: none;
  cursor: pointer;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    box-shadow var(--duration-fast) var(--ease-out);
}

.service-select select:hover {
  background: var(--field-fill-hover);
}

.service-select select:focus-visible {
  background: var(--field-fill-hover);
  box-shadow: inset 0 0 0 2px var(--color-primary);
}

.service-select select option {
  background: var(--surface-raised);
  color: var(--color-base-content);
}

.service-select-chevron {
  position: absolute;
  right: 0.65rem;
  width: 14px;
  height: 14px;
  color: var(--color-faint);
  pointer-events: none;
}

.rail-summary {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
  margin-bottom: 0.35rem;
  color: var(--color-faint);
  font-size: 0.6875rem;
}

.endpoint-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
  margin: 0;
  padding: 0;
  border: 0;
  list-style: none;
}

.endpoint {
  display: grid;
  grid-template-columns: 46px minmax(0, 1fr);
  gap: 0.55rem;
  align-items: start;
  width: 100%;
  padding: 0.5rem 0.6rem;
  border: 0;
  border-radius: var(--radius-chip);
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    box-shadow var(--duration-base) var(--ease-out);
}

.endpoint:hover {
  background: color-mix(in oklab, var(--surface-sheet) 75%, transparent);
}

.endpoint.active {
  background: color-mix(
    in oklab,
    var(--color-primary) 14%,
    var(--surface-raised)
  );
}

.method {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 42px;
  height: 20px;
  padding: 0 0.3rem;
  border-radius: 6px;
  font-family: var(--font-mono);
  font-size: 0.5625rem;
  font-weight: 500;
  letter-spacing: 0.02em;
}

.method.lg {
  min-width: 48px;
  height: 24px;
  font-size: 0.625rem;
}

.method-get {
  background: color-mix(in oklab, var(--color-info) 14%, transparent);
  color: var(--color-info);
}

.method-post {
  background: color-mix(in oklab, var(--color-success) 14%, transparent);
  color: var(--color-success);
}

.method-put,
.method-patch {
  background: color-mix(in oklab, var(--color-warning) 16%, transparent);
  color: var(--color-warning);
}

.method-delete {
  background: color-mix(in oklab, var(--color-error) 14%, transparent);
  color: var(--color-error);
}

.method-head,
.method-options {
  background: color-mix(in oklab, var(--color-base-300) 70%, transparent);
  color: var(--color-faint);
}

.endpoint-body {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
  transition: transform var(--duration-fast) var(--ease-out);
}

.endpoint-path {
  color: var(--color-base-content);
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  line-height: 1.4;
  word-break: break-all;
}

.endpoint-summary {
  overflow: hidden;
  color: var(--color-faint);
  font-size: 0.6875rem;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.show-more {
  width: 100%;
  margin-top: 0.5rem;
  padding: 0.4rem;
  border: 0;
  border-radius: var(--radius-chip);
  background: var(--field-fill);
  color: var(--color-dim);
  font-family: var(--font-sans);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
}

.show-more:hover {
  background: var(--field-fill-hover);
}

.restricted-group {
  margin-top: 0.65rem;
}

.restricted-toggle {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 0.5rem 0.6rem;
  border: 0;
  border-radius: var(--radius-chip);
  background: var(--field-fill);
  color: var(--color-faint);
  font-family: var(--font-sans);
  font-size: 0.75rem;
  font-weight: 700;
  cursor: pointer;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    color var(--duration-fast) var(--ease-out);
}

.restricted-toggle:hover {
  background: var(--field-fill-hover);
  color: var(--color-base-content);
}

.restricted-toggle[aria-expanded="true"] {
  color: var(--color-base-content);
}

.restricted-label {
  display: inline-flex;
  align-items: baseline;
  gap: 0.35rem;
}

.restricted-count {
  color: var(--color-faint);
  font-family: var(--font-mono);
  font-size: 0.625rem;
  font-weight: 500;
}

.restricted-chevron {
  width: 14px;
  height: 14px;
  color: var(--color-faint);
  transition: transform var(--duration-base) var(--ease-out);
}

.restricted-chevron.open {
  transform: rotate(180deg);
}

.restricted-list {
  margin-top: 3px;
}

.rail-empty {
  margin: 0.75rem 0 0;
  color: var(--color-faint);
  font-size: 0.75rem;
  line-height: 1.5;
}

.api-stage {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 0.85fr);
  min-width: 0;
  min-height: 0;
  height: 100%;
  border-radius: var(--radius-card);
  background: var(--surface-sheet);
  overflow: hidden;
}

@keyframes pane-in {
  from {
    opacity: 0;
    transform: translateY(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.api-request-pane {
  min-width: 0;
  min-height: 0;
  overflow-y: auto;
  padding: 1.25rem 1.5rem 2.5rem;
  scrollbar-width: thin;
  animation: pane-in 200ms var(--ease-out) both;
}

.api-response-pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  border: 0;
  background: var(--surface-well-soft);
  overflow: hidden;
}

.response-pane-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.65rem;
  min-height: 48px;
  padding: 0.65rem 1.25rem;
  border: 0;
  flex-shrink: 0;
}

.response-pane-title {
  color: var(--color-faint);
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.response-copy {
  margin-left: auto;
}

.response-content {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 0.85rem 1.25rem 1.25rem;
  overflow: hidden;
  animation: pane-in 220ms var(--ease-out) both;
}

.operation-empty-wrap {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem;
}

.operation-head {
  padding-bottom: 0;
  border: 0;
  margin-bottom: 1.25rem;
}

.operation-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.operation-path {
  color: var(--color-dim);
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  word-break: break-all;
}

.operation-summary {
  margin: 0.7rem 0 0.3rem;
  color: var(--color-base-content);
  font-size: 1.5rem;
  font-weight: 800;
  letter-spacing: -0.022em;
  line-height: 1.15;
}

.operation-desc {
  margin: 0;
  max-width: 46rem;
  color: var(--color-dim);
  font-size: 0.9375rem;
  line-height: 1.65;
}

.restricted-banner {
  display: flex;
  align-items: flex-start;
  gap: 0.65rem;
  margin-bottom: 1rem;
  padding: 0.75rem 0.9rem;
  border-radius: var(--radius-input);
  background: color-mix(
    in oklab,
    var(--color-warning) 11%,
    var(--surface-raised)
  );
  color: var(--color-dim);
}

.restricted-banner svg {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
  margin-top: 1px;
  color: var(--color-warning);
}

.restricted-banner-title {
  display: block;
  margin-bottom: 0.15rem;
  color: var(--color-base-content);
  font-size: 0.75rem;
  font-weight: 800;
}

.restricted-banner-hint {
  display: block;
  font-size: 0.75rem;
  line-height: 1.5;
}

.operation-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  margin-top: 0.65rem;
}

.chip-deprecated {
  display: inline-flex;
  align-items: center;
  height: 20px;
  padding: 0 0.45rem;
  border-radius: 9999px;
  background: color-mix(in oklab, var(--color-error) 12%, transparent);
  color: var(--color-error);
  font-size: 0.625rem;
  font-weight: 700;
}

.panel {
  margin-top: 1.1rem;
  padding: 1.1rem 1.15rem;
  border-radius: var(--radius-input);
  background: var(--surface-raised);
}

.panel h3 {
  margin: 0 0 0.75rem;
  color: var(--color-base-content);
  font-size: 0.9375rem;
  font-weight: 700;
  letter-spacing: -0.005em;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.75rem;
}

.panel-head h3 {
  margin: 0;
}

.request-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.6fr);
  gap: 0.75rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  min-width: 0;
}

.field-label {
  display: flex;
  align-items: baseline;
  gap: 0.35rem;
  color: var(--color-faint);
  font-size: 0.6875rem;
  font-weight: 700;
}

.required {
  color: var(--color-primary);
  font-size: 0.5625rem;
  font-weight: 700;
}

.input,
.textarea {
  width: 100%;
  min-width: 0;
  border: 0;
  border-radius: var(--radius-chip);
  background: var(--field-fill);
  color: var(--color-base-content);
  font-family: var(--font-sans);
  font-size: 0.8125rem;
  line-height: 1.4;
  outline: none;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    box-shadow var(--duration-fast) var(--ease-out);
}

.input:hover,
.textarea:hover {
  background: var(--field-fill-hover);
}

.input {
  height: 38px;
  padding: 0 0.7rem;
}

.textarea {
  min-height: 10rem;
  padding: 0.65rem 0.75rem;
  font-family: var(--font-mono);
  font-size: 0.75rem;
  line-height: 1.65;
  resize: vertical;
}

.input:focus,
.textarea:focus {
  background: var(--field-fill-hover);
  box-shadow: inset 0 0 0 2px var(--color-primary);
}

.input::placeholder,
.textarea::placeholder {
  color: color-mix(in oklab, var(--color-faint) 75%, transparent);
}

.field-hint {
  color: var(--color-faint);
  font-size: 0.6875rem;
  line-height: 1.4;
}

.server-value {
  display: block;
  padding: 0.55rem 0.7rem;
  border: 0;
  border-radius: var(--radius-chip);
  background: var(--field-fill);
  color: var(--color-dim);
  font-family: var(--font-mono);
  font-size: 0.75rem;
  word-break: break-all;
}

.token-box {
  position: relative;
  display: block;
}

.token-box .input {
  padding-right: 3.6rem;
}

.token-toggle {
  position: absolute;
  right: 0.35rem;
  top: 50%;
  transform: translateY(-50%);
  padding: 0.2rem 0.35rem;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--color-primary);
  font-family: var(--font-sans);
  font-size: 0.6875rem;
  font-weight: 700;
  cursor: pointer;
}

.token-toggle:hover {
  background: color-mix(in oklab, var(--color-primary) 10%, transparent);
}

.param-group-title {
  margin: 0.75rem 0 0.4rem;
  color: var(--color-faint);
  font-size: 0.6875rem;
  font-weight: 700;
}

.param-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
}

.body-type-field {
  max-width: 24rem;
  margin-bottom: 0.75rem;
}

.body-editor {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.body-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.hint {
  color: var(--color-faint);
  font-size: 0.6875rem;
  line-height: 1.4;
}

.hint.error {
  color: var(--color-error);
}

.hint.warning {
  color: var(--color-warning);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
}

.schema-details {
  margin-top: 0.85rem;
}

.schema-details summary {
  color: var(--color-dim);
  font-size: 0.75rem;
  font-weight: 700;
  cursor: pointer;
}

.schema-details summary:hover {
  color: var(--color-primary);
}

.schema-details[open] summary {
  margin-bottom: 0.5rem;
}

.send-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  margin-top: 1rem;
}

.send {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 40px;
  padding: 0 1.05rem;
  border: 0;
  border-radius: 9999px;
  background: var(--color-primary);
  color: var(--color-primary-content);
  font-family: var(--font-sans);
  font-size: 0.8125rem;
  font-weight: 700;
  cursor: pointer;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    box-shadow var(--duration-base) var(--ease-out),
    transform var(--duration-fast) var(--ease-out),
    opacity var(--duration-fast) var(--ease-out);
}

.send:hover:not(:disabled) {
  background: var(--color-primary-hover);
  box-shadow: 0 10px 22px -12px
    color-mix(in oklab, var(--color-primary) 75%, transparent);
  transform: translateY(-1px);
}

.send:active:not(:disabled) {
  transform: translateY(0.5px) scale(0.97);
}

.send:disabled {
  cursor: not-allowed;
  opacity: 0.45;
}

.quiet {
  padding: 0.25rem 0.5rem;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--color-dim);
  font-family: var(--font-sans);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    color var(--duration-fast) var(--ease-out);
}

.quiet:hover {
  background: color-mix(in oklab, var(--color-base-300) 70%, transparent);
  color: var(--color-base-content);
}

.response-empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem;
  color: var(--color-faint);
  font-size: 0.8125rem;
  text-align: center;
}

.response-empty p {
  margin: 0;
  color: inherit;
}

.response-status {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.2rem 0.5rem;
  border-radius: 8px;
  font-family: var(--font-mono);
  font-size: 0.75rem;
  font-weight: 500;
}

.tone-success {
  background: color-mix(in oklab, var(--color-success) 13%, transparent);
  color: var(--color-success);
}

.tone-info {
  background: color-mix(in oklab, var(--color-info) 13%, transparent);
  color: var(--color-info);
}

.tone-warning {
  background: color-mix(in oklab, var(--color-warning) 15%, transparent);
  color: var(--color-warning);
}

.tone-error {
  background: color-mix(in oklab, var(--color-error) 13%, transparent);
  color: var(--color-error);
}

.status-text {
  font-family: var(--font-sans);
  font-size: 0.6875rem;
  font-weight: 600;
}

.response-duration {
  color: var(--color-faint);
  font-family: var(--font-mono);
  font-size: 0.6875rem;
}

.response-head .quiet {
  margin-left: auto;
}

.response-url {
  margin: 0.55rem 0 0.75rem;
  color: var(--color-faint);
  font-size: 0.6875rem;
}

.response-url code {
  color: inherit;
  font-family: var(--font-mono);
  word-break: break-all;
}

.response-error {
  padding: 0.75rem 0.9rem;
  border-radius: 12px;
  background: color-mix(in oklab, var(--color-error) 10%, transparent);
  color: var(--color-error);
  font-size: 0.8125rem;
}

.response-error-hint {
  display: block;
  margin-top: 0.3rem;
  font-size: 0.75rem;
  opacity: 0.85;
}

.response-tabs {
  display: flex;
  gap: 2px;
  width: fit-content;
  margin-bottom: 0.6rem;
  padding: 3px;
  border: 0;
  border-radius: var(--radius-chip);
  background: var(--surface-sheet);
}

.response-tabs button {
  padding: 0.4rem 0.7rem;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--color-faint);
  font-family: var(--font-sans);
  font-size: 0.75rem;
  font-weight: 600;
  cursor: pointer;
  transition:
    background-color var(--duration-fast) var(--ease-out),
    color var(--duration-fast) var(--ease-out);
}

.response-tabs button:hover {
  color: var(--color-dim);
}

.response-tabs button.active {
  background: var(--field-fill);
  color: var(--color-primary);
}

.response-body {
  flex: 1;
  min-height: 0;
  margin: 0;
  padding: 0.9rem 1rem;
  border: 0;
  border-radius: var(--radius-input);
  background: var(--surface-sheet);
  color: var(--color-dim);
  font-family: var(--font-mono);
  font-size: 0.75rem;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
  overflow: auto;
}

:deep(.json-key) {
  color: var(--color-primary);
}

:deep(.json-string) {
  color: var(--color-success);
}

:deep(.json-number) {
  color: var(--color-info);
}

:deep(.json-boolean) {
  color: var(--color-warning);
}

:deep(.json-null) {
  color: var(--color-faint);
}

.response-headers {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
  overflow-y: auto;
  padding: 0.5rem;
  border: 0;
  border-radius: var(--radius-input);
  background: var(--surface-sheet);
}

.header-row {
  display: grid;
  grid-template-columns: 12rem minmax(0, 1fr);
  gap: 0.75rem;
  padding: 0.45rem 0.6rem;
  border: 0;
  border-radius: 8px;
  background: var(--surface-well-soft);
  font-size: 0.6875rem;
}

.header-key {
  color: var(--color-faint);
  font-family: var(--font-mono);
}

.header-value {
  color: var(--color-dim);
  font-family: var(--font-mono);
  word-break: break-all;
}

.operation-empty {
  padding: 2rem;
  border-radius: var(--radius-card);
  background: var(--surface-well-soft);
}

.operation-empty h2 {
  margin: 0 0 0.35rem;
  color: var(--color-base-content);
  font-size: 1.25rem;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.operation-empty p {
  margin: 0;
  color: var(--color-dim);
  font-size: 0.875rem;
}

.api-loading {
  max-width: 48rem;
  padding: 1.25rem 0;
}

.api-loading p {
  margin: 1rem 0 0;
  color: var(--color-faint);
  font-size: 0.8125rem;
}

.skeleton {
  border-radius: 8px;
  background: color-mix(in oklab, var(--color-base-300) 70%, transparent);
  animation: api-sweep 1.4s ease-in-out infinite;
}

.skeleton-head {
  width: 45%;
  height: 28px;
  margin-bottom: 1rem;
}

.skeleton-row {
  width: 100%;
  height: 14px;
  margin-bottom: 0.65rem;
}

.skeleton-row.short {
  width: 65%;
}

@keyframes api-sweep {
  0%,
  100% {
    opacity: 0.5;
  }
  50% {
    opacity: 1;
  }
}

.api-error {
  padding: 1rem 1.15rem;
  border-radius: var(--radius-input);
  background: color-mix(in oklab, var(--color-error) 10%, transparent);
  color: var(--color-error);
  font-size: 0.875rem;
  line-height: 1.6;
}

.api-error a {
  color: inherit;
  font-weight: 700;
}

@media (max-width: 1200px) {
  .api-stage {
    grid-template-columns: 1fr;
    overflow-y: auto;
  }

  .api-request-pane {
    overflow: visible;
  }

  .api-response-pane {
    margin-top: 1rem;
    border: 0;
    border-radius: var(--radius-card);
    overflow: visible;
  }

  .response-content {
    overflow: visible;
  }

  .response-body {
    max-height: 28rem;
  }
}

@media (max-width: 960px) {
  .api {
    height: auto;
    min-height: 100dvh;
    overflow: visible;
  }

  .api-workspace {
    grid-template-columns: 1fr;
    overflow: visible;
  }

  .api-rail {
    max-height: 440px;
    border: 0;
  }

  .api-stage {
    height: auto;
    overflow: visible;
  }

  .api-top-link {
    display: none;
  }
}

@media (max-width: 700px) {
  .api-topbar {
    padding: 0 0.75rem;
  }

  .api-download,
  .api-version {
    display: none;
  }

  .api-request-pane {
    padding: 1rem;
  }

  .request-grid,
  .param-grid,
  .form-grid {
    grid-template-columns: 1fr;
  }

  .header-row {
    grid-template-columns: 1fr;
    gap: 0.1rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .skeleton,
  .api-request-pane,
  .response-content {
    animation: none;
  }
}
</style>
