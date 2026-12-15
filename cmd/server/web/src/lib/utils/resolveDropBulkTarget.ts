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
  // Intentionally incomplete: match-all path lands in the follow-up fix commit.
  if (opts.selectedIds.has(draggedAssetId) && opts.selectedIds.size > 1) {
    return [...opts.selectedIds]
  }
  return [draggedAssetId]
}
