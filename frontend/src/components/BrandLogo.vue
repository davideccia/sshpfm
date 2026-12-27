<script lang="ts" setup>
/**
 * The sshpfm logo, inlined from the masters in brand/ ("Condotto S": the S
 * of ssh as a conduit between two ports, plus the monoline wordmark). Drawn
 * in currentColor, so the caller colours it with a text utility and sizes it
 * with a height utility; the width follows the viewBox.
 *
 * The paths are the masters' geometry, unchanged: do not retype the
 * wordmark in a font or redraw the parts (brand/GUIDELINES.md §6).
 */
import {computed} from 'vue'

const props = withDefaults(defineProps<{
  variant?: 'horizontal' | 'stacked' | 'symbol' | 'wordmark'
}>(), {
  variant: 'horizontal',
})

// Where each part sits in each lockup, copied from final-horizontal.svg and
// final-stacked.svg. The symbol and the wordmark are both drawn on their own
// 256-high masters, so a lockup is only a viewBox and two transforms.
const layouts = {
  horizontal: {viewBox: '0 0 696 256', symbol: '', wordmark: 'translate(296 25.6) scale(0.8)'},
  stacked: {viewBox: '0 0 476 470', symbol: 'translate(123 10) scale(0.9)', wordmark: 'translate(13 260) scale(0.9)'},
  symbol: {viewBox: '0 0 256 256', symbol: '', wordmark: null},
  wordmark: {viewBox: '0 0 500 256', symbol: null, wordmark: ''},
} as const

const layout = computed(() => layouts[props.variant])
</script>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    :viewBox="layout.viewBox"
    role="img"
    aria-label="sshpfm"
    class="block w-auto shrink-0"
  >
    <g v-if="layout.symbol !== null" :transform="layout.symbol || undefined" fill="currentColor">
      <path
        d="M180 84 A52 44 0 1 0 128 128 A52 44 0 1 1 76 172"
        fill="none"
        stroke="currentColor"
        stroke-width="30"
        stroke-linecap="round"
      />
      <circle cx="213" cy="51" r="24"/>
      <circle cx="43" cy="205" r="24"/>
    </g>
    <g
      v-if="layout.wordmark !== null"
      :transform="layout.wordmark || undefined"
      fill="none"
      stroke="currentColor"
      stroke-width="20"
      stroke-linecap="round"
      stroke-linejoin="round"
    >
      <path d="M49 111 A22 19 0 1 0 27 130 A22 19 0 1 1 5 149"/>
      <path d="M123 111 A22 19 0 1 0 101 130 A22 19 0 1 1 79 149"/>
      <path d="M161 44 V170"/>
      <path d="M161 132 A26 28 0 0 1 201 132 V170"/>
      <path d="M239 92 V214"/>
      <circle cx="274" cy="131" r="28"/>
      <path d="M366 52 A17 17 0 0 0 347 69 V170"/>
      <path d="M328 92 H366"/>
      <path d="M407 92 V170"/>
      <path d="M407 130 A18 28 0 0 1 443 130 V170"/>
      <path d="M443 130 A18 28 0 0 1 479 130 V170"/>
    </g>
  </svg>
</template>
