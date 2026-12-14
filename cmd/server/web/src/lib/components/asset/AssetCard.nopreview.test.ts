import type { Asset } from '$lib/api'
import { render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import AssetCard from './AssetCard.svelte'

function makeAsset(overrides: Partial<Asset> = {}): Asset {
  return {
    id: 'asset-1',
    original_filename: 'flat.psd',
    mime_type: 'image/vnd.adobe.photoshop',
    size: 1024,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    tags: [],
    variant_count: 0,
    variants_rebuilding: false,
    version_count: 1,
    ...overrides,
  } as Asset
}

describe('AssetCard — no preview state', () => {
  it('shows Processing while thumbnail_key is missing', () => {
    render(AssetCard, {
      asset: makeAsset({ thumbnail_key: undefined }),
      onclick: vi.fn(),
    })
    expect(screen.getByText(/processing/i)).toBeInTheDocument()
  })

  it('shows No preview with extension instead of an endless spinner', () => {
    render(AssetCard, {
      asset: makeAsset({
        thumbnail_key: '__no_preview__',
        thumbnail_content_type: 'application/x-damask-no-preview',
      }),
      onclick: vi.fn(),
    })
    expect(screen.queryByText(/processing/i)).not.toBeInTheDocument()
    expect(screen.getByText(/no preview/i)).toBeInTheDocument()
    expect(screen.getByText(/\.psd/i)).toBeInTheDocument()
  })
})
