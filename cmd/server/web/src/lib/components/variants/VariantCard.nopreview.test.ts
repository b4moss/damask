import type { Variant } from '$lib/api'
import { render, screen, waitFor } from '@testing-library/svelte'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import VariantCard from './VariantCard.svelte'

const apiFetchRaw = vi.fn()

vi.mock('$lib/api', async () => {
  const actual = await vi.importActual<typeof import('$lib/api')>('$lib/api')
  return {
    ...actual,
    apiFetchRaw: (...args: unknown[]) => apiFetchRaw(...args),
  }
})

function makeVariant(overrides: Partial<Variant> = {}): Variant {
  return {
    id: 'var-1',
    type: 'image_resize',
    title: 'Resize',
    size: 100,
    created_at: '2026-01-01T00:00:00Z',
    is_shared: false,
    ...overrides,
  } as Variant
}

const noop = () => {}

describe('VariantCard — no preview after failed thumb', () => {
  beforeEach(() => {
    apiFetchRaw.mockReset()
  })

  it('shows No preview when thumb endpoint returns 404', async () => {
    apiFetchRaw.mockResolvedValue(new Response(null, { status: 404 }))
    render(VariantCard, {
      variant: makeVariant({ thumbnail_url: null }),
      assetId: 'asset-1',
      assetMimeType: 'image/vnd.adobe.photoshop',
      isSelected: false,
      onSelect: noop,
      onVariantUpdated: noop,
      onVariantsUpdated: noop,
      onDelete: noop,
      onPromote: noop,
      onThumbnailUpdated: noop,
      onSwapped: noop,
      onRerun: noop,
      onReuse: noop,
    })
    await waitFor(() => {
      expect(screen.getByText(/no preview/i)).toBeInTheDocument()
    })
    expect(screen.queryByText(/generating preview/i)).not.toBeInTheDocument()
  })
})
