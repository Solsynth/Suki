export const SECTION_SLUGS = [
  "solar-network",
  "solwatt",
  "groovybox",
  "maidkit",
  "goatcraft",
  "snya",
] as const;

export type SectionSlug = (typeof SECTION_SLUGS)[number];

const SECTION_SET: ReadonlySet<string> = new Set(SECTION_SLUGS);

export function sectionFromPath(pathname: string): SectionSlug | null {
  const match = pathname.match(/^\/(?:en|zh)\/([^/]+)(?:\/|$)/);
  if (!match) return null;
  return SECTION_SET.has(match[1]) ? (match[1] as SectionSlug) : null;
}
