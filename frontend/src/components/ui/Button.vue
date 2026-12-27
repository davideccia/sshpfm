<script lang="ts" setup>
import {computed} from 'vue'

const props = withDefaults(defineProps<{
  variant?: 'primary' | 'secondary' | 'danger'
  type?: 'button' | 'submit'
}>(), {
  variant: 'secondary',
  type: 'button',
})

// Lime is a light accent, so the primary fill carries canvas-coloured text
// (8.6:1 on lime-500), never white (1.5:1). It rests on the -strong step and
// brightens to the brand step on hover. Danger is a dark fill, so white.
const variants: Record<NonNullable<typeof props.variant>, string> = {
  primary: 'bg-accent-strong text-canvas shadow-neu-out not-disabled:hover:bg-accent',
  secondary: 'bg-canvas text-ink shadow-neu-out not-disabled:hover:bg-hover',
  danger: 'bg-danger-strong text-white shadow-neu-out not-disabled:hover:bg-danger',
}

const variantClass = computed(() => variants[props.variant])
</script>

<template>
  <button
    :type="type"
    class="inline-flex shrink-0 cursor-pointer items-center justify-center gap-2
           whitespace-nowrap rounded-xl px-4 py-2
           text-sm font-semibold transition-[box-shadow,background-color] duration-150
           outline-none focus-visible:outline-2 focus-visible:outline-offset-2
           focus-visible:outline-accent
           not-disabled:active:shadow-neu-in not-disabled:active:scale-[0.99]
           disabled:cursor-not-allowed disabled:opacity-40"
    :class="variantClass"
  >
    <slot/>
  </button>
</template>
