import { describe, expect, it } from 'vitest'
import { shouldIgnoreShortcutTarget } from './dispatcher'

describe('shouldIgnoreShortcutTarget', () => {
  it('ignores text inputs and textareas', () => {
    const input = document.createElement('input')
    input.type = 'text'
    expect(shouldIgnoreShortcutTarget(input)).toBe(true)

    const textarea = document.createElement('textarea')
    expect(shouldIgnoreShortcutTarget(textarea)).toBe(true)
  })

  it('does not ignore checkbox inputs so arrow keys can move selection', () => {
    const checkbox = document.createElement('input')
    checkbox.type = 'checkbox'
    expect(shouldIgnoreShortcutTarget(checkbox)).toBe(false)
    // tinykeys defaults to ignoring all `input` elements; initDispatcher must
    // pass shouldIgnoreShortcutTarget via options.ignore (covered by this
    // predicate) so checkbox focus does not swallow ArrowDown.
  })

  it('does not ignore ordinary buttons or divs', () => {
    expect(shouldIgnoreShortcutTarget(document.createElement('button'))).toBe(
      false
    )
    expect(shouldIgnoreShortcutTarget(document.createElement('div'))).toBe(
      false
    )
  })
})
