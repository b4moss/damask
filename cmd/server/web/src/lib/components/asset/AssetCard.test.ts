import type { Asset } from '$lib/api'
import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi } from 'vitest'
import AssetCard from './AssetCard.svelte'

function makeAsset(overrides: Partial<Asset> = {}): Asset {
  return {
    id: 'asset-1',
    original_filename: 'photo.jpg',
    mime_type: 'image/jpeg',
    size: 1024,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    tags: [],
    variant_count: 0,
    variants_rebuilding: false,
    version_count: 1,
    thumbnail_key: 'thumb.jpg',
    ...overrides,
  } as Asset
}

function renderCard(
  props: Partial<{
    asset: Asset
    onclick: (e: MouseEvent) => void
    onToggleSelect: (e: MouseEvent) => void
    selectionActive: boolean
    isSelected: boolean
    showCheckbox: boolean
  }> = {}
) {
  return render(AssetCard, {
    asset: makeAsset(),
    onclick: vi.fn(),
    onToggleSelect: vi.fn(),
    selectionActive: false,
    isSelected: false,
    showCheckbox: true,
    ...props,
  })
}

describe('AssetCard — selection checkbox display', () => {
  it('renders a checkbox when showCheckbox is true', () => {
    renderCard()
    expect(screen.getByRole('checkbox')).toBeInTheDocument()
  })

  it('does not render a checkbox when showCheckbox is false', () => {
    renderCard({ showCheckbox: false })
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument()
  })

  it('keeps the checkbox visually hidden when idle (not selected, selection inactive)', () => {
    renderCard({ isSelected: false, selectionActive: false })
    const checkbox = screen.getByRole('checkbox')
    const wrap = checkbox.closest('[data-testid="asset-select-checkbox"]')
    expect(wrap).toHaveClass('opacity-0')
    expect(wrap).toHaveClass('group-hover:opacity-100')
  })

  it('shows the checkbox when selectionActive is true', () => {
    renderCard({ selectionActive: true })
    const wrap = screen
      .getByRole('checkbox')
      .closest('[data-testid="asset-select-checkbox"]')
    expect(wrap).toHaveClass('opacity-100')
  })

  it('shows the checkbox when the card is selected', () => {
    renderCard({ isSelected: true })
    const checkbox = screen.getByRole('checkbox')
    expect(checkbox).toBeChecked()
    const wrap = checkbox.closest('[data-testid="asset-select-checkbox"]')
    expect(wrap).toHaveClass('opacity-100')
  })
})

describe('AssetCard — selection checkbox interaction', () => {
  it('calls onToggleSelect when the checkbox is clicked, without opening the card', async () => {
    const onclick = vi.fn()
    const onToggleSelect = vi.fn()
    renderCard({ onclick, onToggleSelect })

    await fireEvent.click(screen.getByRole('checkbox'))

    expect(onToggleSelect).toHaveBeenCalledTimes(1)
    expect(onclick).not.toHaveBeenCalled()
  })

  it('passes shiftKey through when Shift+clicking the checkbox (range select)', async () => {
    const onToggleSelect = vi.fn()
    renderCard({ onToggleSelect })

    await fireEvent.click(screen.getByRole('checkbox'), { shiftKey: true })

    expect(onToggleSelect).toHaveBeenCalledTimes(1)
    const event = onToggleSelect.mock.calls[0][0] as MouseEvent
    expect(event.shiftKey).toBe(true)
  })

  it('still opens the detail view when clicking the card body', async () => {
    const onclick = vi.fn()
    const onToggleSelect = vi.fn()
    renderCard({ onclick, onToggleSelect })

    await fireEvent.click(screen.getByRole('button', { name: /photo\.jpg/i }))

    expect(onclick).toHaveBeenCalledTimes(1)
    expect(onToggleSelect).not.toHaveBeenCalled()
  })
})
