import type { Asset, AssetMatchFilter } from '$lib/api'
import { matchFiltersEqual } from '$lib/api'

let selectedIds = $state(new Set<string>())
let lastSelectedIndex = $state(-1)
let matchAll = $state(false)
let matchingTotal = $state<number | null>(null)
let matchFilter = $state<AssetMatchFilter | null>(null)

export const selectionStore = {
  get selectedIds() {
    return selectedIds
  },
  get lastSelectedIndex() {
    return lastSelectedIndex
  },
  get matchAll() {
    return matchAll
  },
  get matchingTotal() {
    return matchingTotal
  },
  get matchFilter() {
    return matchFilter
  },
  get effectiveCount() {
    return matchAll && matchingTotal != null ? matchingTotal : selectedIds.size
  },

  handleCardClick(
    asset: Asset,
    index: number,
    assets: readonly Asset[],
    event: MouseEvent,
    isEditor: boolean
  ): boolean {
    if (!isEditor) return false

    if (
      event.shiftKey &&
      lastSelectedIndex >= 0 &&
      lastSelectedIndex !== index
    ) {
      clearMatchAllState()
      const next = new Set(selectedIds)
      const lo = Math.min(lastSelectedIndex, index)
      const hi = Math.max(lastSelectedIndex, index)
      for (let i = lo; i <= hi; i++) next.add(assets[i].id)
      selectedIds = next
      return true
    }

    if (event.shiftKey || selectedIds.size > 0) {
      clearMatchAllState()
      const next = new Set(selectedIds)
      if (next.has(asset.id)) {
        next.delete(asset.id)
      } else {
        next.add(asset.id)
        lastSelectedIndex = index
      }
      selectedIds = next
      return true
    }

    return false
  },

  selectByIds(ids: string[]) {
    clearMatchAllState()
    const next = new Set(selectedIds)
    for (const id of ids) next.add(id)
    selectedIds = next
  },

  toggle(asset: Asset, index: number) {
    clearMatchAllState()
    const next = new Set(selectedIds)
    if (next.has(asset.id)) {
      next.delete(asset.id)
      selectedIds = next
      if (next.size === 0) lastSelectedIndex = -1
      return
    }

    next.add(asset.id)
    selectedIds = next
    lastSelectedIndex = index
  },

  remove(id: string) {
    clearMatchAllState()
    const next = new Set(selectedIds)
    next.delete(id)
    selectedIds = next
    if (selectedIds.size === 0) lastSelectedIndex = -1
  },

  clear() {
    selectedIds = new Set()
    lastSelectedIndex = -1
    clearMatchAllState()
  },

  selectAll(assets: readonly Asset[]) {
    clearMatchAllState()
    selectedIds = new Set(assets.map((a) => a.id))
    lastSelectedIndex = assets.length - 1
  },

  selectAllMatching(total: number, filter: AssetMatchFilter) {
    matchAll = true
    matchingTotal = total
    matchFilter = { ...filter }
  },

  clearMatchAll() {
    clearMatchAllState()
  },

  /**
   * When match-all is active and the library filter changes, clear the entire
   * selection (not just the match-all flag) so bulk actions cannot target a
   * stale page selection under a different query.
   */
  syncMatchFilter(current: AssetMatchFilter) {
    if (!matchAll || !matchFilter) return
    if (!matchFiltersEqual(matchFilter, current)) {
      selectedIds = new Set()
      lastSelectedIndex = -1
      clearMatchAllState()
    }
  },

  invertSelection(assets: readonly Asset[]) {
    clearMatchAllState()
    const next = new Set<string>()
    for (const a of assets) {
      if (!selectedIds.has(a.id)) next.add(a.id)
    }
    selectedIds = next
    lastSelectedIndex = -1
  },

  moveSelectionTo(index: number, assets: readonly Asset[]) {
    clearMatchAllState()
    const clamped = Math.max(0, Math.min(assets.length - 1, index))
    selectedIds = new Set([assets[clamped].id])
    lastSelectedIndex = clamped
  },
}

function clearMatchAllState() {
  matchAll = false
  matchingTotal = null
  matchFilter = null
}
