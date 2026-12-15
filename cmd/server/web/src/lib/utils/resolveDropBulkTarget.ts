import type { AssetMatchFilter, BulkAssetTarget } from '$lib/api'

/** Resolve which assets a sidebar drop should move. */
export function resolveDropBulkTarget(
  draggedAssetId: string,
  opts: {
    selectedIds: ReadonlySet<string>
    matchAll: boolean
    matchFilter: AssetMatchFilter | null
  }
): BulkAssetTarget {
  if (opts.matchAll && opts.matchFilter) {
    return { match: opts.matchFilter }
  }
  if (opts.selectedIds.has(draggedAssetId) && opts.selectedIds.size > 1) {
    return [...opts.selectedIds]
  }
  return [draggedAssetId]
}
