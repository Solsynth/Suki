/* Small OpenAPI helpers. The generated document uses refs heavily, so every
   view resolves them through these functions instead of reading `$ref` by
   hand. The helpers deliberately keep unknown shapes readable rather than
   throwing: a hand-built response map should still render as `any`. */

export function resolveRef(spec: any, schema: any): any {
  let node = schema ?? {};
  let guard = 0;
  while (node && typeof node === "object" && node.$ref && guard < 24) {
    const { $ref, ...siblings } = node;
    const parts = String($ref).replace(/^#\//, "").split("/");
    let target = spec;
    for (const part of parts) {
      target = target?.[part];
    }
    if (!target) return node;
    node = { ...target, ...siblings };
    guard += 1;
  }
  return node ?? {};
}

export function mergeSchema(spec: any, schema: any): any {
  const resolved = resolveRef(spec, schema);

  if (Array.isArray(resolved.allOf)) {
    const { allOf, ...rest } = resolved;
    const parts = allOf.map((part: any) => mergeSchema(spec, part));
    const properties = Object.assign(
      {},
      ...parts.map((part: any) => part.properties ?? {}),
      rest.properties ?? {},
    );
    const required = [
      ...new Set([
        ...parts.flatMap((part: any) => part.required ?? []),
        ...(rest.required ?? []),
      ]),
    ];
    return { ...rest, properties, required };
  }

  if (Array.isArray(resolved.oneOf) || Array.isArray(resolved.anyOf)) {
    const variants = resolved.oneOf ?? resolved.anyOf;
    if (variants.length) {
      return { ...resolved, ...mergeSchema(spec, variants[0]) };
    }
  }

  return resolved;
}

export function objectProperties(spec: any, schema: any): Record<string, any> {
  return mergeSchema(spec, schema).properties ?? {};
}

export function schemaLabel(spec: any, schema: any): string {
  const resolved = mergeSchema(spec, schema);
  if (Array.isArray(resolved.enum) && resolved.enum.length) {
    return resolved.enum.map((value: any) => JSON.stringify(value)).join(" | ");
  }
  if (resolved.type === "array") {
    return `array of ${schemaLabel(spec, resolved.items)}`;
  }
  if (resolved.type) {
    return resolved.format
      ? `${resolved.type} (${resolved.format})`
      : resolved.type;
  }
  if (resolved.properties) return "object";
  return "any";
}

export function exampleFor(
  spec: any,
  schema: any,
  depth = 0,
  seen = new Set<string>(),
): any {
  const raw = schema ?? {};
  let nextSeen = seen;
  if (raw.$ref) {
    if (seen.has(raw.$ref)) return null;
    nextSeen = new Set(seen);
    nextSeen.add(raw.$ref);
  }

  const resolved = mergeSchema(spec, raw);
  if (resolved.example !== undefined) return resolved.example;
  if (resolved.default !== undefined) return resolved.default;
  if (resolved.const !== undefined) return resolved.const;
  if (Array.isArray(resolved.enum) && resolved.enum.length)
    return resolved.enum[0];
  if (depth > 5) return null;

  const type =
    resolved.type ??
    (resolved.properties ? "object" : resolved.items ? "array" : "string");

  if (type === "object") {
    const properties: Record<string, any> = resolved.properties ?? {};
    const required = new Set<string>(resolved.required ?? []);
    const entries = Object.entries(properties);
    const picked = entries
      .filter(([name]) => required.has(name) || entries.length <= 8)
      .slice(0, 10);
    const object: Record<string, any> = {};
    for (const [name, property] of picked) {
      object[name] = exampleFor(spec, property, depth + 1, nextSeen);
    }
    if (!picked.length && resolved.additionalProperties) {
      object.key = exampleFor(
        spec,
        resolved.additionalProperties,
        depth + 1,
        nextSeen,
      );
    }
    return object;
  }

  if (type === "array") {
    return [exampleFor(spec, resolved.items ?? {}, depth + 1, nextSeen)];
  }

  if (type === "integer" || type === "number") return 0;
  if (type === "boolean") return false;

  if (type === "string") {
    if (resolved.format === "date-time") return new Date().toISOString();
    if (resolved.format === "date")
      return new Date().toISOString().slice(0, 10);
    if (resolved.format === "uuid")
      return "00000000-0000-0000-0000-000000000000";
    if (resolved.format === "email") return "name@example.com";
    return "";
  }

  return null;
}

export function exampleBody(spec: any, content: any): string {
  if (!content) return "";
  const schema = content.schema ?? {};
  return JSON.stringify(exampleFor(spec, schema), null, 2);
}

export function isJsonContentType(contentType: string): boolean {
  return contentType.includes("json");
}

export function isFormContentType(contentType: string): boolean {
  return contentType.includes("form");
}

export function parameterSchema(spec: any, parameter: any): any {
  return mergeSchema(spec, parameter.schema ?? {});
}
