<script lang="ts" setup>
import {computed, nextTick, ref} from 'vue'
import {
  PhPlugs as Plugs,
  PhPlus as Plus,
  PhTag as TagIcon,
  PhWarningCircle as WarningCircle,
} from '@phosphor-icons/vue'
import AppHeader from './AppHeader.vue'
import TagEditor from './TagEditor.vue'
import TagGroup from './TagGroup.vue'
import Button from './ui/Button.vue'
import {useConnections} from '../composables/useConnections'
import {useTags} from '../composables/useTags'
import {useTunnels} from '../composables/useTunnels'
import {filterGroups, groupConnections} from '../lib/groups'
import type * as store from '../../bindings/sshpfm/store/models'

/**
 * The main screen: the top bar, then every connection as a card, grouped
 * by its exact Tag set. Anything that edits a connection or opens Settings
 * goes up to App, which owns the drawer.
 */
const emit = defineEmits<{
  'create-connection': [tags: store.Tag[]]
  'edit-connection': [id: number]
  settings: []
}>()

const {connections, isLoading, error, refresh} = useConnections()
const {tags, error: tagsError} = useTags()
const {error: tunnelError} = useTunnels()

// One message, most urgent first: a tunnel failure, then a failed
// connection load, then a failed Tag reload.
const banner = computed(() => tunnelError.value || error.value || tagsError.value)

const query = ref('')
const addingTag = ref(false)

const groups = computed(() => groupConnections(connections.value, tags.value))
const visibleGroups = computed(() => filterGroups(groups.value, query.value))

const isEmpty = computed(() => connections.value.length === 0 && tags.value.length === 0)

function startAddTag() {
  query.value = ''
  addingTag.value = true
}

async function onTagAdded(id: number) {
  addingTag.value = false
  await refresh()
  await nextTick()
  // Groups are alphabetical, so a new Tag may land well below the fold.
  const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  document.getElementById(`group-tag-${id}`)?.scrollIntoView({
    block: 'nearest',
    behavior: reduce ? 'auto' : 'smooth',
  })
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <AppHeader
      v-model:query="query"
      @new-tag="startAddTag"
      @new-connection="emit('create-connection', [])"
      @settings="emit('settings')"
    />

    <main class="flex min-h-0 flex-1 flex-col gap-8 overflow-y-auto p-6">
      <p
        v-if="banner"
        role="alert"
        class="m-0 flex items-start gap-2 rounded-lg border border-danger/40
               bg-danger-wash px-3 py-2 text-xs leading-relaxed text-danger"
      >
        <WarningCircle :size="16" weight="fill" class="mt-px shrink-0"/>
        {{ banner }}
      </p>

      <TagEditor v-if="addingTag" @saved="onTagAdded" @cancel="addingTag = false"/>

      <p v-if="isLoading && connections.length === 0" class="m-0 text-sm text-ink-muted">Loading…</p>

      <div
        v-else-if="isEmpty && !addingTag"
        class="flex flex-1 flex-col items-center justify-center gap-4 text-center"
      >
        <Plugs :size="44" weight="light" class="text-ink-faint"/>
        <div class="flex flex-col gap-1">
          <p class="m-0 text-base font-semibold text-ink">No connections yet</p>
          <p class="m-0 text-sm text-ink-muted">
            Create a connection, or start with a tag to group the ones to come.
          </p>
        </div>
        <div class="flex gap-2">
          <Button variant="secondary" @click="startAddTag">
            <TagIcon :size="16" weight="bold"/>
            New tag
          </Button>
          <Button variant="primary" @click="emit('create-connection', [])">
            <Plus :size="16" weight="bold"/>
            New connection
          </Button>
        </div>
      </div>

      <div
        v-else-if="query.trim() && visibleGroups.length === 0"
        class="flex flex-col items-start gap-2"
      >
        <p class="m-0 text-sm text-ink-muted">No connections match “{{ query.trim() }}”.</p>
        <Button variant="secondary" @click="query = ''">Clear search</Button>
      </div>

      <template v-else>
        <TagGroup
          v-for="group in visibleGroups"
          :key="group.key"
          :group="group"
          @create-connection="tags => emit('create-connection', tags)"
          @edit-connection="id => emit('edit-connection', id)"
          @tags-changed="refresh"
        />
      </template>
    </main>
  </div>
</template>
