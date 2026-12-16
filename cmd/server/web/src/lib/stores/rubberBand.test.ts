import { describe, expect, it, vi } from 'vitest'
import { createRubberBand } from './rubberBand.svelte'

function rect(left: number, top: number, width: number, height: number) {
  return {
    left,
    top,
    right: left + width,
    bottom: top + height,
    width,
    height,
    x: left,
    y: top,
    toJSON() {
      return this
    },
  } as DOMRect
}

function mountLibrary() {
  document.body.innerHTML = `
    <main class="library-content">
      <div class="group">
        <div class="sticky">Images</div>
        <div class="group-scroll">
          <div data-asset-id="visible"></div>
          <div data-asset-id="clipped"></div>
          <div data-asset-id="far"></div>
        </div>
      </div>
      <div class="group">
        <div class="sticky">Video</div>
        <div class="group-scroll">
          <div data-asset-id="video-visible"></div>
        </div>
      </div>
    </main>
  `
  const main = document.querySelector('main') as HTMLElement
  const groupScroll = main.querySelector('.group-scroll') as HTMLElement
  const visible = main.querySelector('[data-asset-id="visible"]') as HTMLElement
  const clipped = main.querySelector('[data-asset-id="clipped"]') as HTMLElement
  const far = main.querySelector('[data-asset-id="far"]') as HTMLElement
  const videoVisible = main.querySelector(
    '[data-asset-id="video-visible"]'
  ) as HTMLElement
  const videoScroll = main.querySelectorAll(
    '.group-scroll'
  )[1] as HTMLElement

  // Main viewport.
  vi.spyOn(main, 'getBoundingClientRect').mockReturnValue(rect(0, 0, 400, 400))

  // Images group scrollport at y=100..200.
  vi.spyOn(groupScroll, 'getBoundingClientRect').mockReturnValue(
    rect(0, 100, 400, 100)
  )
  // Visible card inside the scrollport.
  vi.spyOn(visible, 'getBoundingClientRect').mockReturnValue(
    rect(10, 110, 100, 70)
  )
  // Clipped/hidden card: rect overlaps a tall rubber band, but sits entirely
  // above the group scrollport (overflow-clipped / scrolled out).
  vi.spyOn(clipped, 'getBoundingClientRect').mockReturnValue(
    rect(10, 40, 100, 50)
  )
  // Far card below the scrollport.
  vi.spyOn(far, 'getBoundingClientRect').mockReturnValue(rect(10, 220, 100, 70))

  // Video group lower on the page.
  vi.spyOn(videoScroll, 'getBoundingClientRect').mockReturnValue(
    rect(0, 260, 400, 100)
  )
  vi.spyOn(videoVisible, 'getBoundingClientRect').mockReturnValue(
    rect(10, 270, 100, 70)
  )

  return { main }
}

describe('rubberBand visibility clipping', () => {
  it('ignores assets whose rects intersect the band but are outside their group scrollport', () => {
    const { main } = mountLibrary()
    const rb = createRubberBand(() => main)
    const selected: string[] = []

    // Tall drag covering the clipped phantom rect (y=40) and the visible card.
    rb.onMouseDown(
      {
        shiftKey: true,
        button: 0,
        clientX: 20,
        clientY: 40,
        target: main,
        preventDefault() {},
      } as unknown as MouseEvent
    )
    rb.onMouseMove({ clientX: 90, clientY: 170 } as MouseEvent)
    rb.onMouseUp((ids) => selected.push(...ids))

    expect(selected).toEqual(['visible'])
    expect(selected).not.toContain('clipped')
    expect(selected).not.toContain('far')
  })

  it('can select visible assets across multiple groups in one drag', () => {
    const { main } = mountLibrary()
    const rb = createRubberBand(() => main)
    const selected: string[] = []

    rb.onMouseDown(
      {
        shiftKey: true,
        button: 0,
        clientX: 20,
        clientY: 110,
        target: main,
        preventDefault() {},
      } as unknown as MouseEvent
    )
    rb.onMouseMove({ clientX: 90, clientY: 320 } as MouseEvent)
    rb.onMouseUp((ids) => selected.push(...ids))

    expect(selected).toEqual(['visible', 'video-visible'])
    expect(selected).not.toContain('clipped')
    expect(selected).not.toContain('far')
  })
})
