<script lang="ts" setup>
import {onMounted, reactive, ref} from 'vue'
import {PhCheck as Check, PhWarningCircle as WarningCircle} from '@phosphor-icons/vue'
import Button from './ui/Button.vue'
import {useTags} from '../composables/useTags'
import {MAX_TAG_LABEL, TAG_SWATCHES, nextSwatch, sameLabel} from '../lib/tags'
import type * as store from '../../bindings/sshpfm/store/models'

/**
 * Adds a Tag, or renames and recolours `tag`. It saves on its own and
 * emits `saved` with the Tag's id; the owner then reloads the board.
 * Allowed while tunnels are up: no tunnel's settings depend on a Tag.
 */
const props = defineProps<{
  tag?: store.Tag
}>()

const emit = defineEmits<{
  saved: [id: number]
  cancel: []
}>()

const {tags, create, update} = useTags()

const draft = reactive({
  label: props.tag?.label ?? '',
  color: props.tag?.color ?? nextSwatch(tags.value.length),
})
const error = ref('')
const isSaving = ref(false)
const labelInput = ref<HTMLInputElement | null>(null)

// Add and rename are both one click away from typing.
onMounted(() => labelInput.value?.focus())

async function save() {
  if (isSaving.value) return
  const label = draft.label.trim()
  if (!label) {
    error.value = 'Label is required'
    return
  }
  const id = props.tag?.id ?? 0
  if (tags.value.some(t => t.id !== id && sameLabel(t.label, label))) {
    error.value = `A tag named “${label}” already exists`
    return
  }
  isSaving.value = true
  try {
    const value: store.Tag = {id, label, color: draft.color}
    const savedId = id === 0 ? await create(value) : (await update(value), id)
    emit('saved', savedId)
  } catch (e) {
    error.value = String(e)
  } finally {
    isSaving.value = false
  }
}
</script>

<template>
  <form
    class="flex w-full max-w-[460px] flex-col gap-3 rounded-2xl bg-canvas p-4 shadow-neu-in-sm"
    :aria-label="tag ? `Edit tag ${tag.label}` : 'New tag'"
    @submit.prevent="save"
    @keydown.esc.prevent="emit('cancel')"
  >
    <label class="flex flex-col gap-1">
      <span class="text-xs font-semibold text-ink-muted">Label</span>
      <input
        ref="labelInput"
        v-model="draft.label"
        type="text"
        :maxlength="MAX_TAG_LABEL"
        class="w-full rounded-xl bg-canvas px-3 py-2 text-sm text-ink shadow-neu-in
               outline-none focus-visible:outline-2 focus-visible:outline-offset-2
               focus-visible:outline-accent"
        :class="error ? 'border border-danger' : ''"
        :aria-invalid="error ? 'true' : undefined"
      />
    </label>

    <fieldset class="m-0 flex flex-col gap-1.5 border-0 p-0">
      <legend class="mb-1 p-0 text-xs font-semibold text-ink-muted">Colour</legend>
      <div class="flex flex-wrap items-center gap-2">
        <button
          v-for="swatch in TAG_SWATCHES"
          :key="swatch"
          type="button"
          class="inline-flex size-7 cursor-pointer items-center justify-center rounded-lg
                 bg-canvas outline-none transition-[box-shadow] duration-150
                 focus-visible:outline-2 focus-visible:outline-offset-1
                 focus-visible:outline-accent"
          :class="draft.color === swatch ? 'shadow-neu-in-sm' : 'shadow-neu-out-sm'"
          :aria-label="`Colour ${swatch}`"
          :aria-pressed="draft.color === swatch"
          @click="draft.color = swatch"
        >
          <span class="size-3 rounded-full" :style="{backgroundColor: swatch}"/>
        </button>
        <!-- Native picker for any other colour: on macOS it opens the
             system colour panel. -->
        <label
          class="inline-flex h-7 cursor-pointer items-center gap-2 rounded-lg px-2
                 text-xs text-ink-muted shadow-neu-out-sm
                 focus-within:outline-2 focus-within:outline-offset-1
                 focus-within:outline-accent"
        >
          <input
            v-model="draft.color"
            type="color"
            class="size-4 cursor-pointer rounded-full border-0 bg-transparent p-0"
          />
          Custom
        </label>
        <code class="font-mono text-xs text-ink-faint">{{ draft.color }}</code>
      </div>
    </fieldset>

    <p v-if="error" role="alert" class="m-0 flex items-start gap-2 text-xs text-danger">
      <WarningCircle :size="14" weight="fill" class="mt-px shrink-0"/>
      {{ error }}
    </p>

    <div class="flex justify-end gap-2">
      <Button variant="secondary" @click="emit('cancel')">Cancel</Button>
      <Button variant="primary" type="submit" :disabled="isSaving">
        <Check :size="16" weight="bold"/>
        {{ tag ? 'Save' : 'Add tag' }}
      </Button>
    </div>
  </form>
</template>
