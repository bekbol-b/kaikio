// Optional text blocks of a service description and of the master's "about"
// (#13), in the order the pages show them. Labels: locales `block.<key>`.
export const SERVICE_BLOCKS = ["includes", "for_whom", "lasts", "prepare", "aftercare"] as const;
export const ABOUT_BLOCKS = ["experience", "education", "materials"] as const;

export type ServiceBlock = (typeof SERVICE_BLOCKS)[number];
export type AboutBlock = (typeof ABOUT_BLOCKS)[number];
export type Blocks<K extends string> = Partial<Record<K, string>>;

/** Matches the API limit per block. */
export const MAX_BLOCK = 500;

export const hasBlocks = (b: Record<string, string | undefined> | null | undefined) =>
  !!b && Object.values(b).some((v) => v?.trim());
