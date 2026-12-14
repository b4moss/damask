import type { Asset, AssetListResponse } from '$lib/api'
import { assetsStore } from '$lib/stores/assets.svelte'
import { render, waitFor } from '@testing-library/svelte'
import {
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from 'vitest'
import AssetGrid from './AssetGrid.svelte'

const { mockList } = vi.hoisted(() => ({
  mockList: vi.fn(),
}))

vi.mock('$lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('$lib/api')>()
  return {
    ...actual,
    assetApi: {
      ...actual.assetApi,
      list: mockList,
      thumbUrl: (id: string) => `/api/v1/assets/${id}/thumb`,
    },
    openThumbnailEvents: () => {
      const source = {
        addEventListener: vi.fn(),
        close: vi.fn(),
        readyState: 1,
        onerror: null as ((ev: Event) => void) | null,
      }
      return source as unknown as EventSource
    },
  }
})

vi.mock('$lib/components/asset/AssetCard.svelte', async () => {
  const { default: Mock } = await import('./AssetCardMock.svelte')
  return { default: Mock }
})

vi.mock('$lib/components/ui/GeometricBackground.svelte', async () => {
  const { default: Mock } = await import('./EmptyMock.svelte')
  return { default: Mock }
})

vi.mock('$lib/components/OnboardingScreen.svelte', async () => {
  const { default: Mock } = await import('./EmptyMock.svelte')
  return { default: Mock }
})

type MockObserverInstance = {
  callback: IntersectionObserverCallback
  observe: (el: Element) => void
  disconnect: () => void
  el: Element | null
}

/**
 * IntersectionObserver only notifies on intersection *transitions*.
 * This mock fires once when observe() is called (initial intersecting state),
 * then stays silent until observe() runs again — the same gap that leaves
 * infinite scroll stuck after ~2 pages when appends do not re-arm the observer.
 */
function installIntersectionObserverMock() {
  const instances: MockObserverInstance[] = []

  class MockIntersectionObserver {
    readonly root: Element | Document | null = null
    readonly rootMargin: string
    readonly thresholds: ReadonlyArray<number> = [0]
    private el: Element | null = null
    private readonly callback: IntersectionObserverCallback
    private readonly instance: MockObserverInstance

    constructor(
      callback: IntersectionObserverCallback,
      options?: IntersectionObserverInit
    ) {
      this.callback = callback
      this.rootMargin = options?.rootMargin ?? '0px'
      this.instance = {
        callback,
        el: null,
        observe: (el: Element) => this.observe(el),
        disconnect: () => this.disconnect(),
      }
      instances.push(this.instance)
    }

    observe(el: Element) {
      this.el = el
      this.instance.el = el
      queueMicrotask(() => {
        if (this.el !== el) return
        this.callback(
          [{ isIntersecting: true, target: el } as IntersectionObserverEntry],
          this as unknown as IntersectionObserver
        )
      })
    }

    disconnect() {
      this.el = null
      this.instance.el = null
    }

    unobserve() {}

    takeRecords(): IntersectionObserverEntry[] {
      return []
    }
  }

  vi.stubGlobal('IntersectionObserver', MockIntersectionObserver)
  return instances
}

function stubMatchMedia() {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
  )
}

function makeAsset(index: number, overrides: Partial<Asset> = {}): Asset {
  return {
    id: `asset-${index}`,
    workspace_id: 'ws-1',
    original_filename: `file-${index}.jpg`,
    mime_type: 'image/jpeg',
    size: 1000 + index,
    tags: [],
    version_count: 1,
    variant_count: 0,
    variants_rebuilding: false,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function pageResponse(
  start: number,
  count: number,
  nextCursor: string | undefined
): AssetListResponse {
  return {
    assets: Array.from({ length: count }, (_, i) => makeAsset(start + i)),
    next_cursor: nextCursor,
  }
}

function mockThreePagesPlusEnd() {
  mockList.mockImplementation(
    async (params: { cursor?: string; q?: string; limit?: number } = {}) => {
      await Promise.resolve()
      if (!params.cursor) {
        return pageResponse(1, 20, 'cursor-page-2')
      }
      if (params.cursor === 'cursor-page-2') {
        return pageResponse(21, 20, 'cursor-page-3')
      }
      if (params.cursor === 'cursor-page-3') {
        return pageResponse(41, 20, 'cursor-page-4')
      }
      if (params.cursor === 'cursor-page-4') {
        return pageResponse(61, 10, undefined)
      }
      throw new Error(`unexpected cursor: ${params.cursor}`)
    }
  )
}

const gridProps = {
  seenSplashScreen: true,
  sort: 'taken_at' as const,
  gridMode: 'compact' as const,
  isDraggingFiles: false,
  onCardClick: vi.fn(),
  onDismissOnboarding: vi.fn(),
  onDragOver: vi.fn(),
  onDragLeave: vi.fn(),
  onDrop: vi.fn(),
  onMouseDown: vi.fn(),
  onSearchEntireWorkspace: vi.fn(),
}

/** Drain microtasks / macrotasks so IO callbacks and awaited loads settle. */
async function flushLoads(rounds = 8) {
  for (let i = 0; i < rounds; i++) {
    await Promise.resolve()
    await new Promise((r) => setTimeout(r, 0))
  }
}

describe('AssetGrid infinite scroll', () => {
  beforeAll(() => {
    stubMatchMedia()
    const elementPrototype = Element.prototype as unknown as {
      animate?: typeof Element.prototype.animate
    }
    if (elementPrototype.animate) return
    elementPrototype.animate = vi.fn(() => {
      const animation = {
        cancel: vi.fn(),
        commitStyles: vi.fn(),
        finished: Promise.resolve(),
        onfinish: null as ((event: AnimationPlaybackEvent) => void) | null,
        play: vi.fn(),
      }
      setTimeout(() => animation.onfinish?.({} as AnimationPlaybackEvent), 0)
      return animation as unknown as Animation
    })
  })

  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    localStorage.setItem('library-sort-key', 'taken_at')
    localStorage.setItem('library-sort-asc', 'false')
    stubMatchMedia()
    installIntersectionObserverMock()
    mockThreePagesPlusEnd()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  async function renderGridAndBootstrap() {
    render(AssetGrid, gridProps)
    await assetsStore.load(true)
    // Let the sentinel observer fire once (page 2). Further pages require re-arming.
    await flushLoads()
    return { assetsStore }
  }

  it('keeps loading past page 2 while the sentinel stays intersecting', async () => {
    const { assetsStore: store } = await renderGridAndBootstrap()

    // With the bug, IO is not re-armed after append → stuck at 40 (2 pages).
    // After the fix, continuous intersection must pull page 3+ (≥60 items).
    expect(mockList.mock.calls.length).toBeGreaterThanOrEqual(3)
    expect(store.assets.length).toBeGreaterThanOrEqual(60)

    const cursors = mockList.mock.calls.map(
      (call) => (call[0] as { cursor?: string } | undefined)?.cursor
    )
    expect(cursors).toContain(undefined)
    expect(cursors).toContain('cursor-page-2')
    expect(cursors).toContain('cursor-page-3')
  })

  it('stops loading once next_cursor is exhausted', async () => {
    const { assetsStore: store } = await renderGridAndBootstrap()

    await waitFor(() => {
      expect(store.nextCursor == null).toBe(true)
    })

    expect(store.assets.length).toBe(70)
    const callsAfterExhaustion = mockList.mock.calls.length

    await flushLoads(5)
    expect(mockList.mock.calls.length).toBe(callsAfterExhaustion)
    expect(store.assets.length).toBe(70)
  })

  it('includes the search query on every page request', async () => {
    const { assetsStore: store } = await renderGridAndBootstrap()
    const callsBeforeSearch = mockList.mock.calls.length

    store.query = 'sunset'
    await store.load(true)
    await flushLoads()

    const searchCalls = mockList.mock.calls
      .slice(callsBeforeSearch)
      .filter((call) => (call[0] as { q?: string } | undefined)?.q === 'sunset')

    expect(searchCalls.length).toBeGreaterThanOrEqual(3)
    for (const call of searchCalls) {
      expect((call[0] as { q?: string }).q).toBe('sunset')
    }
    expect(store.assets.length).toBeGreaterThanOrEqual(60)
  })

  it('places the mimetype-sort sentinel on the last non-empty category', async () => {
    mockList.mockResolvedValue({
      assets: [
        makeAsset(1, { mime_type: 'image/jpeg' }),
        makeAsset(2, { mime_type: 'video/mp4' }),
        // No audio / document — last CATEGORY_ORDER entry is empty.
      ],
      // No further pages: this test only checks sentinel placement.
      next_cursor: undefined,
    })

    const { container } = render(AssetGrid, {
      ...gridProps,
      sort: 'mimetype',
    })
    await assetsStore.load(true)
    await flushLoads(5)

    await waitFor(() => {
      expect(container.querySelector('.grid-sentinel')).toBeTruthy()
    })
    expect(container.querySelectorAll('.grid-sentinel')).toHaveLength(1)
  })
})
