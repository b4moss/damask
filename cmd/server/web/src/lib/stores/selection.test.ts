import { beforeEach, describe, expect, it } from 'vitest'
import type { Asset } from '$lib/api'
import { selectionStore } from './selection.svelte'

function makeAsset(id: string): Asset {
  return {
    id,
    workspace_id: 'ws-1',
    original_filename: `${id}.jpg`,
    mime_type: 'image/jpeg',
    size: 10,
    tags: [],
    version_count: 1,
    variant_count: 0,
    variants_rebuilding: false,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  }
}

describe('selectionStore — match all', () => {
  beforeEach(() => {
    selectionStore.clear()
  })

  it('selectAllMatching activates match-all with the matching total', () => {
    const assets = [makeAsset('a1'), makeAsset('a2')]
    selectionStore.selectAll(assets)
    selectionStore.selectAllMatching(42, {
      q: 'promo',
      tags: ['summer'],
    })

    expect(selectionStore.matchAll).toBe(true)
    expect(selectionStore.matchingTotal).toBe(42)
    expect(selectionStore.matchFilter).toEqual({
      q: 'promo',
      tags: ['summer'],
    })
    expect(selectionStore.effectiveCount).toBe(42)
  })

  it('clear() clears match-all state', () => {
    selectionStore.selectAll([makeAsset('a1')])
    selectionStore.selectAllMatching(10, { q: 'x' })
    selectionStore.clear()

    expect(selectionStore.matchAll).toBe(false)
    expect(selectionStore.matchingTotal).toBeNull()
    expect(selectionStore.matchFilter).toBeNull()
    expect(selectionStore.selectedIds.size).toBe(0)
  })

  it('clearMatchAll keeps the page selection but drops match-all', () => {
    selectionStore.selectAll([makeAsset('a1'), makeAsset('a2')])
    selectionStore.selectAllMatching(99, { q: 'batch' })
    selectionStore.clearMatchAll()

    expect(selectionStore.matchAll).toBe(false)
    expect(selectionStore.matchingTotal).toBeNull()
    expect(selectionStore.matchFilter).toBeNull()
    expect(selectionStore.selectedIds.size).toBe(2)
    expect(selectionStore.effectiveCount).toBe(2)
  })

  it('syncMatchFilter clears match-all when the search query changes', () => {
    selectionStore.selectAll([makeAsset('a1')])
    selectionStore.selectAllMatching(5, { q: 'promo', tags: ['a'] })

    selectionStore.syncMatchFilter({ q: 'other', tags: ['a'] })

    expect(selectionStore.matchAll).toBe(false)
    expect(selectionStore.matchingTotal).toBeNull()
    expect(selectionStore.matchFilter).toBeNull()
    expect(selectionStore.selectedIds.size).toBe(0)
  })

  it('syncMatchFilter keeps match-all when filters are unchanged', () => {
    const filter = { q: 'promo', tags: ['a'], project_id: 'p1' }
    selectionStore.selectAll([makeAsset('a1')])
    selectionStore.selectAllMatching(5, filter)

    selectionStore.syncMatchFilter({
      q: 'promo',
      tags: ['a'],
      project_id: 'p1',
    })

    expect(selectionStore.matchAll).toBe(true)
    expect(selectionStore.matchingTotal).toBe(5)
  })
})
