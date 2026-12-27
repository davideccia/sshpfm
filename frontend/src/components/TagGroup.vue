<script lang="ts" setup>
import {computed, ref} from 'vue'
import {
  PhPencilSimple as PencilSimple,
  PhTrash as Trash,
  PhPlus as Plus,
} from '@phosphor-icons/vue'
import ConnectionCard from './ConnectionCard.vue'
import ConfirmDialog from './ConfirmDialog.vue'
import TagEditor from './TagEditor.vue'
import IconButton from './ui/IconButton.vue'
import TagChip from './ui/TagChip.vue'
import {useTags} from '../composables/useTags'
import type {ConnectionGroup} from '../lib/groups'
import type * as store from '../../bindings/sshpfm/store/models'

/**
 * One section of the board. A single-Tag group's header is where that Tag
 * is renamed, recoloured and deleted; a combination only shows its chips,
 * since each of its Tags has a group of its own.
 */
const props = defineProps<{
  group: ConnectionGroup
}>()

const emit = defineEmits<{
  'create-connection': [tags: store.Tag[]]
  'edit-connection': [id: number]
  'tags-changed': []
}>()

const {remove: removeTag} = useTags()

const headingId = computed(() => `group-${props.group.key}-heading`)
const singleTag = computed(() => (props.group.kind === 'single' ? props.group.tags[0] : null))

const editing = ref(false)
const confirmingDelete = ref(false)
const tagError = ref('')

const count = computed(() => {
  const n = props.group.connections.length
  return `${n} connection${n === 1 ? '' : 's'}`
})

const empty = computed(() => props.group.connections.length === 0)

// Shared by the placeholder card and the compact header action.
const newLabel = computed(() => props.group.tags.length
  ? `New connection tagged ${props.group.tags.map(t => t.label).join(' and ')}`
  : 'New connection without tags')

const deleteMessage = computed(() => {
  const tag = singleTag.value
  if (!tag) return ''
  const n = tag.connectionCount ?? 0
  const usage = n === 0
    ? 'No connection uses it.'
    : n === 1
      ? 'It will be removed from 1 connection; the connection stays.'
      : `It will be removed from ${n} connections; the connections stay.`
  return `Delete tag “${tag.label}”? ${usage}`
})

function onSaved() {
  editing.value = false
  emit('tags-changed')
}

async function confirmDelete() {
  confirmingDelete.value = false
  const tag = singleTag.value
  if (!tag) return
  tagError.value = ''
  try {
    await removeTag(tag.id)
    emit('tags-changed')
  } catch (e) {
    tagError.value = String(e)
  }
}
</script>

<template>
  <section :id="`group-${group.key}`" class="flex flex-col gap-4" :aria-labelledby="headingId">
    <TagEditor
      v-if="editing && singleTag"
      :tag="singleTag"
      @saved="onSaved"
      @cancel="editing = false"
    />

    <header v-else class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2">
      <h2 :id="headingId" class="m-0 flex min-w-0 flex-wrap items-center gap-2 text-base font-semibold text-ink">
        <template v-if="group.kind === 'single' && singleTag">
          <span class="size-3 shrink-0 rounded-full shadow-neu-out-sm" :style="{backgroundColor: singleTag.color}" aria-hidden="true"/>
          <span class="truncate">{{ singleTag.label }}</span>
        </template>
        <template v-else-if="group.kind === 'combo'">
          <template v-for="(tag, i) in group.tags" :key="tag.id">
            <span v-if="i > 0" class="text-ink-faint" aria-hidden="true">+</span>
            <TagChip :label="tag.label" :color="tag.color"/>
          </template>
        </template>
        <span v-else class="text-ink-muted">Untagged</span>
      </h2>

      <span class="shrink-0 text-xs text-ink-faint">{{ count }}</span>

      <div v-if="singleTag" class="flex shrink-0 items-center gap-1">
        <IconButton :label="`Edit tag ${singleTag.label}`" @click="editing = true">
          <PencilSimple :size="15"/>
        </IconButton>
        <IconButton tone="danger" :label="`Delete tag ${singleTag.label}`" @click="confirmingDelete = true">
          <Trash :size="15"/>
        </IconButton>
      </div>

      <!-- An empty group (a Tag used only in combinations) skips the card
           grid, so its action lives in the header instead of a 132px card. -->
      <button
        v-if="empty"
        type="button"
        class="inline-flex min-h-7 shrink-0 cursor-pointer items-center gap-1.5 rounded-xl bg-canvas
               px-3 text-xs font-semibold text-ink-muted shadow-neu-out-sm transition-colors
               duration-150 outline-none hover:text-accent-ink active:shadow-neu-in-sm
               focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        :aria-label="newLabel"
        @click="emit('create-connection', group.tags)"
      >
        <Plus :size="14" weight="bold" aria-hidden="true"/>
        New connection
      </button>
    </header>

    <p v-if="tagError" role="alert" class="m-0 text-xs text-danger">{{ tagError }}</p>

    <!-- items-start: a card with its log open grows on its own, without
         stretching the rest of its row. -->
    <div v-if="!empty" class="grid grid-cols-[repeat(auto-fill,minmax(300px,1fr))] items-start gap-5">
      <ConnectionCard
        v-for="c in group.connections"
        :key="c.id"
        :connection="c"
        @edit="emit('edit-connection', c.id)"
      />

      <button
        type="button"
        class="flex min-h-[132px] cursor-pointer flex-col items-center justify-center gap-2
               rounded-2xl bg-canvas p-4 text-sm font-semibold text-ink-muted shadow-neu-in
               transition-colors duration-150 outline-none hover:text-accent-ink
               focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        :aria-label="newLabel"
        @click="emit('create-connection', group.tags)"
      >
        <Plus :size="20" weight="bold"/>
        New connection
      </button>
    </div>

    <ConfirmDialog
      v-if="confirmingDelete && singleTag"
      title="Delete tag"
      :message="deleteMessage"
      @confirm="confirmDelete"
      @cancel="confirmingDelete = false"
    />
  </section>
</template>
