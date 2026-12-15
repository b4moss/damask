/** Library search/filter used when a bulk action targets every matching asset. */
export type AssetMatchFilter = {
  q?: string
  tags?: string[]
  project_id?: string
  folder_id?: string
  collection_id?: string
  mime?: string
  similar_to?: string
  fields?: Array<{ key: string; op: string; value: string }>
}

export type BulkAssetTarget =
  | string[]
  | { assetIds?: string[]; match?: AssetMatchFilter }

/** Build the JSON body for bulk endpoints that accept asset_ids or match. */
export function bulkAssetTargetBody(
  target: BulkAssetTarget,
  extra: Record<string, unknown> = {}
): Record<string, unknown> {
  if (Array.isArray(target)) {
    return { ...extra, asset_ids: target }
  }
  if (target.match) {
    return { ...extra, match: target.match }
  }
  return { ...extra, asset_ids: target.assetIds ?? [] }
}

/** Compare two match filters for equality (used to clear match-all on filter change). */
export function matchFiltersEqual(
  a: AssetMatchFilter | null | undefined,
  b: AssetMatchFilter | null | undefined
): boolean {
  if (a == null && b == null) return true
  if (a == null || b == null) return false
  return JSON.stringify(normalizeMatchFilter(a)) === JSON.stringify(normalizeMatchFilter(b))
}

function normalizeMatchFilter(f: AssetMatchFilter): AssetMatchFilter {
  return {
    q: f.q || undefined,
    tags: f.tags?.length ? [...f.tags].sort() : undefined,
    project_id: f.project_id || undefined,
    folder_id: f.folder_id || undefined,
    collection_id: f.collection_id || undefined,
    mime: f.mime || undefined,
    similar_to: f.similar_to || undefined,
    fields: f.fields?.length
      ? [...f.fields]
          .map((x) => ({ key: x.key, op: x.op, value: x.value }))
          .sort((x, y) =>
            `${x.key}:${x.op}:${x.value}`.localeCompare(
              `${y.key}:${y.op}:${y.value}`
            )
          )
      : undefined,
  }
}
