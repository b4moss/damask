import { beforeEach, describe, expect, it, vi } from 'vitest'
import { scrollAssetIntoView } from './scrollAssetIntoView'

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

describe('scrollAssetIntoView', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
  })

  it('scrolls the group container so a clipped card becomes fully visible', () => {
    document.body.innerHTML = `
      <main class="library-content">
        <div class="sticky-heading" style="height:40px">Images</div>
        <div class="group-scroll"></div>
      </main>
    `
    const main = document.querySelector('main') as HTMLElement
    const heading = document.querySelector('.sticky-heading') as HTMLElement
    const group = document.querySelector('.group-scroll') as HTMLElement
    const card = document.createElement('div')
    card.dataset.assetId = 'a1'
    card.scrollIntoView = vi.fn()
    group.appendChild(card)

    Object.defineProperty(group, 'scrollTop', {
      writable: true,
      value: 0,
    })
    Object.defineProperty(main, 'scrollTop', {
      writable: true,
      value: 0,
    })

    vi.spyOn(group, 'getBoundingClientRect').mockReturnValue(
      rect(0, 100, 400, 200)
    )
    // Card sits below the group scrollport (clipped).
    vi.spyOn(card, 'getBoundingClientRect').mockReturnValue(
      rect(0, 340, 100, 80)
    )
    vi.spyOn(main, 'getBoundingClientRect').mockReturnValue(
      rect(0, 0, 400, 600)
    )
    vi.spyOn(heading, 'getBoundingClientRect').mockReturnValue(
      rect(0, 60, 400, 40)
    )

    scrollAssetIntoView(card)

    // 340+80 - 300 = 120 px past the group bottom → scrollTop += 120
    expect(group.scrollTop).toBeGreaterThan(0)
  })

  it('offsets main scroll so the sticky heading does not cover the card', () => {
    document.body.innerHTML = `
      <main class="library-content">
        <div class="sticky-heading">Images</div>
        <div class="group-scroll"></div>
      </main>
    `
    const main = document.querySelector('main') as HTMLElement
    const heading = document.querySelector('.sticky-heading') as HTMLElement
    const group = document.querySelector('.group-scroll') as HTMLElement
    const card = document.createElement('div')
    card.dataset.assetId = 'a1'
    card.scrollIntoView = vi.fn()
    group.appendChild(card)

    Object.defineProperty(group, 'scrollTop', {
      writable: true,
      value: 0,
    })
    Object.defineProperty(main, 'scrollTop', {
      writable: true,
      value: 0,
    })

    // Group scrollport starts at y=100; sticky heading occupies y=50..90.
    vi.spyOn(group, 'getBoundingClientRect').mockReturnValue(
      rect(0, 100, 400, 300)
    )
    // Card under the sticky heading in the main viewport.
    vi.spyOn(card, 'getBoundingClientRect')
      .mockReturnValueOnce(rect(0, 70, 100, 80)) // group align pass
      .mockReturnValue(rect(0, 70, 100, 80)) // main align pass
    vi.spyOn(main, 'getBoundingClientRect').mockReturnValue(
      rect(0, 0, 400, 600)
    )
    vi.spyOn(heading, 'getBoundingClientRect').mockReturnValue(
      rect(0, 50, 400, 40)
    )

    scrollAssetIntoView(card)

    // topBound = heading.bottom = 90; card.top = 70 → scroll main up
    expect(main.scrollTop).toBeLessThan(0)
  })

  it('scrolls the group so a card under the sticky heading overlap becomes clear', () => {
    document.body.innerHTML = `
      <main class="library-content">
        <div class="sticky-heading">Images & Graphics</div>
        <div class="group-scroll"></div>
      </main>
    `
    const main = document.querySelector('main') as HTMLElement
    const heading = document.querySelector('.sticky-heading') as HTMLElement
    const group = document.querySelector('.group-scroll') as HTMLElement
    const card = document.createElement('div')
    card.dataset.assetId = 'img_001'
    card.scrollIntoView = vi.fn()
    group.appendChild(card)

    Object.defineProperty(group, 'scrollTop', { writable: true, value: 200 })
    Object.defineProperty(main, 'scrollTop', { writable: true, value: 120 })

    // Sticky heading overlaps the top 40px of the group scrollport.
    vi.spyOn(group, 'getBoundingClientRect').mockReturnValue(
      rect(0, 100, 400, 400)
    )
    vi.spyOn(heading, 'getBoundingClientRect').mockReturnValue(
      rect(0, 60, 400, 80)
    )
    vi.spyOn(main, 'getBoundingClientRect').mockReturnValue(
      rect(0, 0, 400, 600)
    )
    // Card flush with the top of the group — covered by the sticky heading.
    vi.spyOn(card, 'getBoundingClientRect').mockReturnValue(
      rect(0, 105, 100, 80)
    )

    scrollAssetIntoView(card)

    // Decrease scrollTop so the card moves below the heading overlap
    // (inset = headingBottom 140 − groupTop 100 = 40, plus pad).
    expect(group.scrollTop).toBeLessThan(200)
  })
})
