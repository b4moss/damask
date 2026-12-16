/**
 * Scroll an asset card into view. Stub — nested group / sticky heading
 * handling lands in the follow-up fix commit.
 */
export function scrollAssetIntoView(el: HTMLElement) {
  el.scrollIntoView({ block: 'nearest' })
}
