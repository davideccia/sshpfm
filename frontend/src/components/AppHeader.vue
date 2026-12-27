<script lang="ts" setup>
import {
  PhMagnifyingGlass as MagnifyingGlass,
  PhGearSix as GearSix,
  PhPlus as Plus,
  PhTag as TagIcon,
} from '@phosphor-icons/vue'
import Button from './ui/Button.vue'
import IconButton from './ui/IconButton.vue'

const query = defineModel<string>('query', {required: true})

const emit = defineEmits<{
  'new-tag': []
  'new-connection': []
  settings: []
}>()
</script>

<template>
  <header class="flex shrink-0 flex-wrap items-center gap-4 px-6 py-4 shadow-neu-bar-edge">
    <!-- Set in the dot-matrix "Dited" face so it reads as the wordmark
         without shipping it as an image. -->
    <h1 class="m-0 font-display text-4xl leading-none tracking-tight text-accent-ink select-none">sshpfm</h1>

    <label class="relative min-w-[200px] flex-1">
      <span class="sr-only">Search connections</span>
      <MagnifyingGlass
        :size="16"
        class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-faint"
        aria-hidden="true"
      />
      <input
        v-model="query"
        type="search"
        placeholder="Search by label, host or tag"
        class="w-full rounded-xl bg-canvas py-2 pr-3 pl-9 text-sm text-ink shadow-neu-in
               outline-none placeholder:text-ink-faint focus-visible:outline-2
               focus-visible:outline-offset-2 focus-visible:outline-accent"
        @keydown.esc="query = ''"
      />
    </label>

    <div class="flex items-center gap-2">
      <Button variant="secondary" @click="emit('new-tag')">
        <TagIcon :size="16" weight="bold"/>
        New tag
      </Button>
      <Button variant="primary" @click="emit('new-connection')">
        <Plus :size="16" weight="bold"/>
        New connection
      </Button>
      <IconButton label="Settings" @click="emit('settings')">
        <GearSix :size="18" weight="bold"/>
      </IconButton>
    </div>
  </header>
</template>
