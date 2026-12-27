<script lang="ts" setup>
import {computed, ref, useId} from 'vue'
import {useModalFocus} from '../../composables/useModalFocus'

const props = withDefaults(defineProps<{
  title: string
  // The two sizes the app actually needs: a confirmation, and a panel
  // holding a full host key.
  width?: 'sm' | 'md'
  // Colours the title only. Used by the host-key prompt, which is a
  // warning rather than a neutral question.
  tone?: 'neutral' | 'warning'
}>(), {
  width: 'sm',
  tone: 'neutral',
})

const emit = defineEmits<{
  cancel: []
}>()

const panel = ref<HTMLElement | null>(null)
const titleId = `${useId()}-title`

const widthClass = computed(() =>
  props.width === 'md' ? 'w-[min(460px,90vw)]' : 'w-[min(360px,90vw)]'
)

const toneClass = computed(() =>
  props.tone === 'warning' ? 'text-state-connecting' : 'text-ink'
)

useModalFocus(panel, () => emit('cancel'))
</script>

<template>
  <!-- Teleported because the dialog is declared inside a card or the
       drawer; leaving it there puts modal content in the middle of that
       region's reading order. -->
  <Teleport to="body">
    <!-- z-50, one step above the drawer (z-40): a confirmation can open
         over it. Nothing else in the app sets a z-index. -->
    <div
      class="fixed inset-0 z-50 flex items-center justify-center bg-scrim p-4"
      @click.self="emit('cancel')"
    >
      <div
        ref="panel"
        class="rounded-2xl bg-canvas p-6 text-left shadow-neu-out
               outline-none"
        :class="widthClass"
        role="alertdialog"
        aria-modal="true"
        :aria-labelledby="titleId"
        tabindex="-1"
      >
        <h3
          :id="titleId"
          class="mb-3 flex items-center gap-2 text-base font-semibold"
          :class="toneClass"
        >
          <slot name="icon"/>
          {{ title }}
        </h3>

        <slot/>

        <div class="mt-6 flex justify-end gap-2">
          <slot name="actions"/>
        </div>
      </div>
    </div>
  </Teleport>
</template>
