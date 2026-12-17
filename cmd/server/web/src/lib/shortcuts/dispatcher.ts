import { tinykeys } from 'tinykeys'
import { ACTION_CONTEXT, DEFAULT_KEYMAP } from './registry'
import { activateGMode } from './sequence'
import type { KeyMap, ShortcutAction } from './types'

const ACTION_EVENT = 'damask:shortcut'

let activeContext = 'grid'

export function setShortcutContext(ctx: string): void {
  activeContext = ctx
}

/** Whether keyboard shortcuts should be ignored for this event target. */
export function shouldIgnoreShortcutTarget(
  target: EventTarget | null
): boolean {
  if (!target || !(target instanceof HTMLElement)) return false
  if (target.isContentEditable) return true
  const tag = target.tagName
  if (tag === 'TEXTAREA' || tag === 'SELECT') return true
  if (tag === 'INPUT') {
    const type = (target as HTMLInputElement).type
    // Allow grid selection arrows while a card checkbox retains focus.
    if (type === 'checkbox' || type === 'radio') return false
    return true
  }
  return false
}

function guarded(fn: (e: KeyboardEvent) => void) {
  return (e: KeyboardEvent) => {
    if (shouldIgnoreShortcutTarget(e.target)) return
    fn(e)
  }
}

function dispatch(action: ShortcutAction): void {
  document.dispatchEvent(
    new CustomEvent<{ action: ShortcutAction }>(ACTION_EVENT, {
      detail: { action },
      bubbles: false,
    })
  )
}

let unbind: (() => void) | null = null

export function initDispatcher(keymap: KeyMap = DEFAULT_KEYMAP): void {
  if (unbind) unbind()

  const bindings: Record<string, (e: KeyboardEvent) => void> = {}

  // g-mode visual indicator: fire when bare 'g' is pressed (sequence preamble)
  bindings['g'] = guarded(() => activateGMode())

  const comboActions: Record<string, ShortcutAction[]> = {}
  for (const [actionStr, combos] of Object.entries(keymap)) {
    const action = actionStr as ShortcutAction
    for (const combo of combos) {
      ;(comboActions[combo] ??= []).push(action)
    }
  }
  for (const [combo, actions] of Object.entries(comboActions)) {
    bindings[combo] = guarded((e) => {
      e.preventDefault()
      const specific = actions.find(
        (a) => ACTION_CONTEXT[a]?.context === activeContext
      )
      const global = actions.find((a) => !ACTION_CONTEXT[a]?.context)
      const action = specific ?? global
      if (action) dispatch(action)
    })
  }

  unbind = tinykeys(window, bindings, {
    // Override tinykeys' default (ignores all `input` elements) so card
    // checkboxes do not swallow grid selection arrows.
    ignore: (event) =>
      event.repeat ||
      event.isComposing ||
      shouldIgnoreShortcutTarget(event.target),
  })
}

export function onAction(
  action: ShortcutAction,
  handler: () => void
): () => void {
  function listener(e: Event) {
    const custom = e as CustomEvent<{ action: ShortcutAction }>
    if (custom.detail.action === action) handler()
  }
  document.addEventListener(ACTION_EVENT, listener)
  return () => document.removeEventListener(ACTION_EVENT, listener)
}

export function triggerAction(action: ShortcutAction): void {
  const meta = ACTION_CONTEXT[action]
  if (meta?.context && meta.context !== activeContext) return
  dispatch(action)
}

export function onActions(
  map: Partial<Record<ShortcutAction, () => void>>
): () => void {
  const unsubs = Object.entries(map).map(([action, handler]) =>
    onAction(action as ShortcutAction, handler!)
  )
  return () => unsubs.forEach((u) => u())
}
