import {onBeforeUnmount, onMounted, type Ref} from 'vue'

const FOCUSABLE = [
  'a[href]',
  'button:not(:disabled)',
  'input:not(:disabled)',
  'select:not(:disabled)',
  'textarea:not(:disabled)',
  '[tabindex]:not([tabindex="-1"])',
].join(', ')

// Open overlays, innermost last. A confirmation can open over the drawer,
// and only the top one may react to Escape or trap Tab: otherwise one
// Escape would close both.
const stack: symbol[] = []

/**
 * Modal keyboard behaviour for an overlay panel, for as long as the calling
 * component is mounted: focus moves into `panel`, Tab cycles inside it,
 * Escape calls `onEscape`, and focus returns to whatever opened it.
 */
export function useModalFocus(panel: Ref<HTMLElement | null>, onEscape: () => void) {
  const token = Symbol('overlay')
  let restoreFocusTo: HTMLElement | null = null

  function onKeydown(e: KeyboardEvent) {
    if (stack[stack.length - 1] !== token) return
    if (e.key === 'Escape') {
      onEscape()
      return
    }
    if (e.key !== 'Tab' || !panel.value) return

    // Without this, Tab walks out of the overlay and onto the controls
    // behind the scrim, which are still reachable by keyboard.
    const items = Array.from(panel.value.querySelectorAll<HTMLElement>(FOCUSABLE))
    if (items.length === 0) {
      e.preventDefault()
      panel.value.focus()
      return
    }

    const first = items[0]
    const last = items[items.length - 1]
    const active = document.activeElement

    if (e.shiftKey && (active === first || active === panel.value)) {
      e.preventDefault()
      last.focus()
    } else if (!e.shiftKey && active === last) {
      e.preventDefault()
      first.focus()
    }
  }

  onMounted(() => {
    restoreFocusTo = document.activeElement as HTMLElement | null
    stack.push(token)
    document.addEventListener('keydown', onKeydown)
    panel.value?.focus()
  })

  onBeforeUnmount(() => {
    const i = stack.indexOf(token)
    if (i !== -1) stack.splice(i, 1)
    document.removeEventListener('keydown', onKeydown)
    // Back to whatever opened the overlay, so keyboard users do not
    // restart from the top of the document.
    restoreFocusTo?.focus()
  })
}
