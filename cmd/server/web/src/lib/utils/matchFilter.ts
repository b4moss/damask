import type { AssetMatchFilter } from '$lib/api'
import { assetsStore } from '$lib/stores/assets.svelte'
import { navigationStore } from '$lib/stores/navigation.svelte'

/** Snapshot of the current library search/filter for match-all bulk actions. */
export function currentMatchFilter(): AssetMatchFilter {
  const filter: AssetMatchFilter = {}
  if (assetsStore.query) filter.q = assetsStore.query
  if (assetsStore.activeTags.length > 0) filter.tags = [...assetsStore.activeTags]
  if (navigationStore.activeProjectId) {
    filter.project_id = navigationStore.activeProjectId
  }
  if (navigationStore.activeFolderId) {
    filter.folder_id = navigationStore.activeFolderId
  }
  if (navigationStore.activeCollectionId) {
    filter.collection_id = navigationStore.activeCollectionId
  }
  if (assetsStore.similarTo) filter.similar_to = assetsStore.similarTo
  if (assetsStore.fieldFilters.length > 0) {
    filter.fields = assetsStore.fieldFilters.map((f) => ({
      key: f.key,
      op: f.op,
      value: f.value,
    }))
  }
  return filter
}
