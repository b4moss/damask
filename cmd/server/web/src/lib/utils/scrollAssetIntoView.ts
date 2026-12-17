/**
 * Scroll an asset card into view inside nested library scroll containers.
 * Handles `.group-scroll` nesting and sticky group headings that sit above
 * the group scroll box and can cover the top of the selected card.
 */
export function scrollAssetIntoView(el: HTMLElement) {
  const group = el.closest('.group-scroll') as HTMLElement | null
  const main =
    (el.closest('main.library-content') as HTMLElement | null) ??
    (el.closest('main') as HTMLElement | null)
  const heading = group?.previousElementSibling as HTMLElement | null

  if (group) {
    // Sticky headings live outside the group scroller but visually overlap its
    // top edge — treat that overlap as an inset inside the group as well.
    const groupTop = group.getBoundingClientRect().top
    const headingBottom = heading
      ? heading.getBoundingClientRect().bottom
      : groupTop
    const groupInset = Math.max(0, headingBottom - groupTop)
    alignWithin(el, group, groupInset)
  }

  if (main) {
    const mainTop = main.getBoundingClientRect().top
    const headingBottom = heading
      ? heading.getBoundingClientRect().bottom
      : mainTop
    const topInset = Math.max(0, headingBottom - mainTop)
    alignWithin(el, main, topInset)
  } else if (!group) {
    el.scrollIntoView({ block: 'nearest' })
  }
}

function alignWithin(
  el: HTMLElement,
  container: HTMLElement,
  topInset: number
) {
  const elRect = el.getBoundingClientRect()
  const box = container.getBoundingClientRect()
  const pad = 8
  const topBound = box.top + topInset + pad
  const bottomBound = box.bottom - pad

  if (elRect.top < topBound) {
    container.scrollTop -= topBound - elRect.top
  } else if (elRect.bottom > bottomBound) {
    container.scrollTop += elRect.bottom - bottomBound
  }
}
