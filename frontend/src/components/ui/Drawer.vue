<script lang="ts" setup>
import {ref, useId} from 'vue'
import {PhX as X} from '@phosphor-icons/vue'
import {useModalFocus} from '../../composables/useModalFocus'

/**
 * A panel sliding in from the right over the board, for the connection
 * form and Settings. It overlays rather than pushes, so the grid behind it
 * never reflows. Mounting it opens it; the owner unmounts it to close.
 */
defineProps<{
  title: string
}>()

const emit = defineEmits<{
  close: []
}>()

const panel = ref<HTMLElement | null>(null)
const titleId = `${useId()}-title`

useModalFocus(panel, () => emit('close'))
</script>

<template>
  <Teleport to="body">
    <!-- z-40: under Dialog (z-50), which can open over the drawer. -->
    <div class="fixed inset-0 z-40 flex justify-end bg-scrim" @click.self="emit('close')">
      <Transition
        appear
        enter-from-class="translate-x-full"
        enter-active-class="transition-transform duration-200 ease-out motion-reduce:transition-none"
      >
        <div
          ref="panel"
          class="flex h-full w-[min(460px,100vw)] flex-col bg-canvas shadow-neu-out outline-none"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          tabindex="-1"
        >
          <header class="flex shrink-0 items-center gap-3 px-6 pt-5 pb-4 shadow-neu-bar-edge">
            <h2 :id="titleId" class="m-0 min-w-0 flex-1 truncate text-lg font-semibold text-ink">
              {{ title }}
            </h2>
            <button
              type="button"
              class="inline-flex cursor-pointer items-center justify-center rounded-lg p-2
                     text-ink-muted transition-colors duration-150 outline-none
                     hover:bg-hover hover:text-ink focus-visible:outline-2
                     focus-visible:outline-offset-1 focus-visible:outline-accent"
              aria-label="Close"
              @click="emit('close')"
            >
              <X :size="16" weight="bold"/>
            </button>
          </header>

          <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
            <slot/>
          </div>
        </div>
      </Transition>
    </div>
  </Teleport>
</template>
