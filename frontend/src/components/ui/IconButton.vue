<script lang="ts" setup>
/**
 * A quiet, icon-only action. `label` is both the accessible name and the
 * tooltip, unless `title` says something more specific (why it is
 * disabled, say). `danger` tints the hover for destructive actions.
 */
withDefaults(defineProps<{
  label: string
  title?: string
  tone?: 'default' | 'danger'
  disabled?: boolean
  pressed?: boolean
}>(), {
  title: undefined,
  tone: 'default',
  disabled: false,
  pressed: undefined,
})
</script>

<template>
  <button
    type="button"
    class="inline-flex shrink-0 cursor-pointer items-center justify-center rounded-lg p-2
           transition-[color,background-color,box-shadow] duration-150 outline-none
           focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-accent
           disabled:cursor-not-allowed disabled:opacity-40"
    :class="[
      pressed ? 'text-ink shadow-neu-in-sm' : 'text-ink-muted',
      tone === 'danger'
        ? 'not-disabled:hover:bg-danger-wash not-disabled:hover:text-danger'
        : 'not-disabled:hover:bg-hover not-disabled:hover:text-accent-ink',
    ]"
    :disabled="disabled"
    :title="title ?? label"
    :aria-label="label"
    :aria-pressed="pressed"
  >
    <slot/>
  </button>
</template>
