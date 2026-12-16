import type { Asset, AssetListResponse } from '$lib/api'
import { assetsStore } from '$lib/stores/assets.svelte'
import { cleanup, render, waitFor } from '@testing-library/svelte'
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
  root: Element | Document | null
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
    readonly root: Element | Document | null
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
      this.root = (options?.root as Element | Document | null | undefined) ?? null
      this.rootMargin = options?.rootMargin ?? '0px'
      this.instance = {
        callback,
        el: null,
        root: this.root,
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

/** Stub scroll metrics so jsdom can model fit vs overflow. */
function stubScrollBox(
  el: HTMLElement,
  metrics: { scrollHeight: number; clientHeight: number; scrollTop?: number }
) {
  Object.defineProperty(el, 'scrollHeight', {
    configurable: true,
    get: () => metrics.scrollHeight,
  })
  Object.defineProperty(el, 'clientHeight', {
    configurable: true,
    get: () => metrics.clientHeight,
  })
  Object.defineProperty(el, 'scrollTop', {
    configurable: true,
    writable: true,
    value: metrics.scrollTop ?? 0,
  })
}

function stubGroupedScrollMetrics(
  container: HTMLElement,
  opts: {
    /** When true, the first .group-scroll overflows (user can scroll). */
    imagesOverflow: boolean
    mainOverflow?: boolean
  }
) {
  const main = container.querySelector('main') as HTMLElement
  stubScrollBox(main, {
    scrollHeight: opts.mainOverflow ? 1200 : 800,
    clientHeight: 800,
  })
  const groups = [
    ...container.querySelectorAll<HTMLElement>('.group-scroll'),
  ]
  groups.forEach((g, i) => {
    const overflow = opts.imagesOverflow && i === 0
    stubScrollBox(g, {
      scrollHeight: overflow ? 900 : 300,
      clientHeight: 300,
    })
  })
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
    cleanup()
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

  it('places one mimetype-sort sentinel per non-empty category inside a group scroll', async () => {
    mockList.mockResolvedValue({
      assets: [
        makeAsset(1, { mime_type: 'image/jpeg' }),
        makeAsset(2, { mime_type: 'video/mp4' }),
        // No audio / document — empty CATEGORY_ORDER entries stay unrendered.
      ],
      // No further pages: this test only checks sentinel / scroll placement.
      next_cursor: undefined,
    })

    const { container } = render(AssetGrid, {
      ...gridProps,
      sort: 'mimetype',
    })
    await assetsStore.load(true)
    await flushLoads(5)

    await waitFor(() => {
      expect(container.querySelectorAll('.grid-sentinel').length).toBe(2)
    })

    const groupScrolls = container.querySelectorAll('.group-scroll')
    expect(groupScrolls).toHaveLength(2)
    for (const scroll of groupScrolls) {
      expect(scroll.querySelector('.grid-sentinel')).toBeTruthy()
      // Heading must stay outside the scroll container (sticky headings).
      expect(scroll.querySelector('h2')).toBeNull()
      const style = (scroll as HTMLElement).style
      expect(style.maxHeight || scroll.className).toMatch(/60vh|max-h/)
      expect(
        style.overflowY === 'auto' ||
          scroll.className.includes('overflow-y-auto')
      ).toBe(true)
    }
  })

  it('observes each mimetype group sentinel with that group scroll as root', async () => {
    const observers = installIntersectionObserverMock()
    mockList.mockResolvedValue({
      assets: [
        makeAsset(1, { mime_type: 'image/jpeg' }),
        makeAsset(2, { mime_type: 'video/mp4' }),
        makeAsset(3, { mime_type: 'audio/mpeg' }),
      ],
      // Exhausted: only assert observer roots, do not append a second page.
      next_cursor: undefined,
    })

    const { container } = render(AssetGrid, {
      ...gridProps,
      sort: 'mimetype',
    })
    await assetsStore.load(true)
    await flushLoads(5)

    await waitFor(() => {
      expect(container.querySelectorAll('.group-scroll').length).toBe(3)
    })

    const groupScrolls = [
      ...container.querySelectorAll('.group-scroll'),
    ] as HTMLElement[]
    const active = observers.filter((o) => o.el != null)
    expect(active.length).toBeGreaterThanOrEqual(3)

    for (const scroll of groupScrolls) {
      const sentinel = scroll.querySelector('.grid-sentinel')
      expect(sentinel).toBeTruthy()
      const matching = active.find((o) => o.el === sentinel)
      expect(matching).toBeTruthy()
      expect(matching!.root).toBe(scroll)
    }
  })

  it('does not auto-page from short group sentinels when a group already overflows', async () => {
    mockList.mockImplementation(
      async (params: { cursor?: string } = {}) => {
        await Promise.resolve()
        if (!params.cursor) {
          return {
            assets: [
              ...Array.from({ length: 18 }, (_, i) =>
                makeAsset(i + 1, { mime_type: 'image/jpeg' })
              ),
              makeAsset(19, { mime_type: 'video/mp4' }),
              makeAsset(20, { mime_type: 'audio/mpeg' }),
            ],
            next_cursor: 'cursor-page-2',
          }
        }
        if (params.cursor === 'cursor-page-2') {
          return {
            assets: Array.from({ length: 20 }, (_, i) =>
              makeAsset(21 + i, { mime_type: 'image/jpeg' })
            ),
            next_cursor: 'cursor-page-3',
          }
        }
        if (params.cursor === 'cursor-page-3') {
          return {
            assets: Array.from({ length: 20 }, (_, i) =>
              makeAsset(41 + i, { mime_type: 'image/jpeg' })
            ),
            next_cursor: undefined,
          }
        }
        throw new Error(`unexpected cursor: ${params.cursor}`)
      }
    )

    const { container } = render(AssetGrid, {
      ...gridProps,
      sort: 'mimetype',
    })
    await assetsStore.load(true)
    await flushLoads(2)
    // Images already overflows — fill-until-scrollable must not run; short
    // Video/Audio sentinels alone must not drain the cursor.
    stubGroupedScrollMetrics(container, { imagesOverflow: true })
    await flushLoads(12)

    expect(assetsStore.assets.length).toBe(20)
    expect(mockList.mock.calls.length).toBe(1)
    expect(container.querySelectorAll('.group-scroll').length).toBe(3)
    expect(container.querySelector('.page-sentinel')).toBeTruthy()
  })

  it('fills pages while content fits with nothing scrollable (no scroll event)', async () => {
    // Models 1440x900 default zoom: first page fits entirely (Images 313/313,
    // page 776/776), so no scroll event can fire. Keep loading until overflow.
    let imageScrollHeight = 313
    mockList.mockImplementation(
      async (params: { cursor?: string } = {}) => {
        await Promise.resolve()
        if (!params.cursor) {
          return {
            assets: [
              ...Array.from({ length: 18 }, (_, i) =>
                makeAsset(i + 1, { mime_type: 'image/jpeg' })
              ),
              makeAsset(19, { mime_type: 'video/mp4' }),
              makeAsset(20, { mime_type: 'audio/mpeg' }),
            ],
            next_cursor: 'cursor-page-2',
          }
        }
        if (params.cursor === 'cursor-page-2') {
          // After this page lands, Images content would overflow 60vh.
          imageScrollHeight = 900
          return {
            assets: Array.from({ length: 20 }, (_, i) =>
              makeAsset(21 + i, { mime_type: 'image/jpeg' })
            ),
            next_cursor: 'cursor-page-3',
          }
        }
        if (params.cursor === 'cursor-page-3') {
          return {
            assets: Array.from({ length: 20 }, (_, i) =>
              makeAsset(41 + i, { mime_type: 'image/jpeg' })
            ),
            next_cursor: undefined,
          }
        }
        throw new Error(`unexpected cursor: ${params.cursor}`)
      }
    )

    const { container } = render(AssetGrid, {
      ...gridProps,
      sort: 'mimetype',
    })
    await assetsStore.load(true)
    await flushLoads(2)

    const applyFitStubs = () => {
      const main = container.querySelector('main') as HTMLElement
      stubScrollBox(main, { scrollHeight: 776, clientHeight: 776 })
      ;[
        ...container.querySelectorAll<HTMLElement>('.group-scroll'),
      ].forEach((g, i) => {
        Object.defineProperty(g, 'scrollHeight', {
          configurable: true,
          get: () => (i === 0 ? imageScrollHeight : 142),
        })
        Object.defineProperty(g, 'clientHeight', {
          configurable: true,
          get: () => (i === 0 ? 313 : 142),
        })
        Object.defineProperty(g, 'scrollTop', {
          configurable: true,
          writable: true,
          value: 0,
        })
      })
    }
    applyFitStubs()

    // Do not dispatch scroll. Re-enter the paging effect via resetDone by
    // reloading the first page, then re-apply fit stubs before fill runs.
    const callsBefore = mockList.mock.calls.length
    await assetsStore.load(true)
    applyFitStubs()
    await flushLoads(20)

    await waitFor(() => {
      expect(assetsStore.assets.length).toBeGreaterThanOrEqual(40)
    })
    // Once Images overflows after page 2, fill stops — must not drain page 3
    // without a user scroll.
    expect(assetsStore.assets.length).toBe(40)
    const cursors = mockList.mock.calls
      .slice(callsBefore)
      .map((c) => (c[0] as { cursor?: string } | undefined)?.cursor)
    expect(cursors).toContain('cursor-page-2')
    expect(cursors).not.toContain('cursor-page-3')
  })

  it('loads only one page per scroll approach to the sentinel', async () => {
    mockList.mockImplementation(
      async (params: { cursor?: string } = {}) => {
        await Promise.resolve()
        if (!params.cursor) {
          return {
            assets: [
              ...Array.from({ length: 18 }, (_, i) =>
                makeAsset(i + 1, { mime_type: 'image/jpeg' })
              ),
              makeAsset(19, { mime_type: 'video/mp4' }),
              makeAsset(20, { mime_type: 'audio/mpeg' }),
            ],
            next_cursor: 'cursor-page-2',
          }
        }
        if (params.cursor === 'cursor-page-2') {
          return {
            assets: Array.from({ length: 20 }, (_, i) =>
              makeAsset(21 + i, { mime_type: 'image/jpeg' })
            ),
            next_cursor: 'cursor-page-3',
          }
        }
        if (params.cursor === 'cursor-page-3') {
          return {
            assets: Array.from({ length: 20 }, (_, i) =>
              makeAsset(41 + i, { mime_type: 'image/jpeg' })
            ),
            next_cursor: undefined,
          }
        }
        throw new Error(`unexpected cursor: ${params.cursor}`)
      }
    )

    const { container } = render(AssetGrid, {
      ...gridProps,
      sort: 'mimetype',
    })
    await assetsStore.load(true)
    await flushLoads(2)
    stubGroupedScrollMetrics(container, { imagesOverflow: true })
    await flushLoads(8)

    expect(assetsStore.assets.length).toBe(20)

    const imageScroll = container.querySelector(
      '.group-scroll'
    ) as HTMLElement
    // Near the end of the Images group.
    imageScroll.scrollTop = 550
    imageScroll.dispatchEvent(new Event('scroll'))
    await flushLoads(10)

    await waitFor(() => {
      expect(assetsStore.assets.length).toBe(40)
    })
    // Idle near the end after one gesture — must not burst to 60+.
    await flushLoads(10)
    expect(assetsStore.assets.length).toBe(40)

    // Another user gesture at the bottom loads exactly one more page
    // (covers the max-scrollTop case where only wheel fires).
    imageScroll.dispatchEvent(new Event('wheel'))
    await flushLoads(10)
    await waitFor(() => {
      expect(assetsStore.assets.length).toBe(60)
    })
    await flushLoads(8)
    expect(assetsStore.assets.length).toBe(60)
  })

  it('wraps date and size groups in per-group scroll containers with sentinels', async () => {
    mockList.mockResolvedValue({
      assets: [
        makeAsset(101, {
          mime_type: 'image/jpeg',
          size: 2_000_000_000,
          created_at: '2026-01-15T00:00:00Z',
        }),
        makeAsset(102, {
          mime_type: 'image/jpeg',
          size: 500_000,
          created_at: '2026-02-15T00:00:00Z',
        }),
      ],
      next_cursor: undefined,
    })

    const { container: dateContainer, unmount: unmountDate } = render(
      AssetGrid,
      { ...gridProps, sort: 'created_at' }
    )
    await assetsStore.load(true)
    await flushLoads(5)

    await waitFor(() => {
      expect(dateContainer.querySelectorAll('.group-scroll').length).toBe(2)
    })
    expect(dateContainer.querySelectorAll('.grid-sentinel')).toHaveLength(2)
    unmountDate()

    const { container: sizeContainer } = render(AssetGrid, {
      ...gridProps,
      sort: 'size',
    })
    await assetsStore.load(true)
    await flushLoads(5)

    await waitFor(() => {
      expect(sizeContainer.querySelectorAll('.group-scroll').length).toBe(2)
    })
    expect(sizeContainer.querySelectorAll('.grid-sentinel')).toHaveLength(2)
  })

  it('keeps table mode on a single main-scroll sentinel without group scrolls', async () => {
    const observers = installIntersectionObserverMock()
    mockList.mockResolvedValue({
      assets: [
        makeAsset(201, { mime_type: 'image/jpeg' }),
        makeAsset(202, { mime_type: 'video/mp4' }),
      ],
      next_cursor: undefined,
    })

    const { container } = render(AssetGrid, {
      ...gridProps,
      gridMode: 'table',
      sort: 'mimetype',
    })
    await assetsStore.load(true)
    await flushLoads(5)

    await waitFor(() => {
      expect(container.querySelector('.grid-sentinel')).toBeTruthy()
    })
    expect(container.querySelectorAll('.group-scroll')).toHaveLength(0)
    expect(container.querySelectorAll('.grid-sentinel')).toHaveLength(1)

    const active = observers.filter((o) => o.el != null)
    expect(active.length).toBeGreaterThanOrEqual(1)
    // Table mode observes against the main library scroll element (or null),
    // never a .group-scroll root.
    for (const obs of active) {
      if (obs.root instanceof Element) {
        expect(obs.root.classList.contains('group-scroll')).toBe(false)
      }
    }
  })
})
