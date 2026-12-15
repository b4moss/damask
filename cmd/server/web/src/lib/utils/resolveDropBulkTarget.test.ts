import { describe, expect, it } from 'vitest'
import { resolveDropBulkTarget } from './resolveDropBulkTarget'

describe('resolveDropBulkTarget', () => {
  it('returns only the dragged asset when it is not part of a multi-selection', () => {
    expect(
      resolveDropBulkTarget('a1', {
        selectedIds: new Set(['a2']),
        matchAll: false,
        matchFilter: null,
      })
    ).toEqual(['a1'])
  })

  it('expands to all selected ids when dragging one of a multi-selection', () => {
    expect(
      resolveDropBulkTarget('a1', {
        selectedIds: new Set(['a1', 'a2', 'a3']),
        matchAll: false,
        matchFilter: null,
      })
    ).toEqual(['a1', 'a2', 'a3'])
  })

  it('routes through the match filter when match-all is active', () => {
    const match = { q: 'promo' }
    expect(
      resolveDropBulkTarget('a1', {
        selectedIds: new Set(['a1', 'a2']),
        matchAll: true,
        matchFilter: match,
      })
    ).toEqual({ match })
  })

  it('still uses the match filter when the dragged id is outside the loaded selection page', () => {
    const match = { q: 'promo', similar_to: 'anchor' }
    expect(
      resolveDropBulkTarget('later-page-asset', {
        selectedIds: new Set(['a1', 'a2']),
        matchAll: true,
        matchFilter: match,
      })
    ).toEqual({ match })
  })
})
