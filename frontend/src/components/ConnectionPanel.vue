<script lang="ts" setup>
import {computed, ref} from 'vue'
import {PhTrash as Trash, PhWarningCircle as WarningCircle} from '@phosphor-icons/vue'
import ConnectionForm from './ConnectionForm.vue'
import ConfirmDialog from './ConfirmDialog.vue'
import Button from './ui/Button.vue'
import {useConnections, type ConnectionDraft} from '../composables/useConnections'
import {useTunnels} from '../composables/useTunnels'
import type {TagRef} from '../lib/tags'
import type * as store from '../../bindings/sshpfm/store/models'

/**
 * The drawer's body for a connection: the form, saving it, and deleting
 * the connection. `connection` null means a new one, seeded with
 * `initialTags`. Emits `done` once the change is stored.
 */
const props = defineProps<{
  connection: store.Connection | null
  initialTags: TagRef[]
}>()

const emit = defineEmits<{
  done: []
  cancel: []
}>()

const {create, update, remove} = useConnections()
const {stateOf} = useTunnels()

const error = ref('')
const isSaving = ref(false)
const confirmingDelete = ref(false)

// The backend refuses to edit or delete a running tunnel's connection; the
// card already disables Edit, but a tunnel can be started from elsewhere
// while the drawer is open.
const isUp = computed(() => {
  if (!props.connection) return false
  const state = stateOf(props.connection.id)
  return state === 'active' || state === 'connecting'
})

async function run(action: () => Promise<unknown>) {
  if (isSaving.value) return
  error.value = ''
  isSaving.value = true
  try {
    await action()
    emit('done')
  } catch (e) {
    // Stay open, so the user does not lose what they typed.
    error.value = String(e)
  } finally {
    isSaving.value = false
  }
}

function handleSubmit(value: ConnectionDraft) {
  const current = props.connection
  if (!current) {
    run(() => create(value))
    return
  }
  // hasPassword and tags are read-only on the backend; sending the current
  // values back keeps the payload a complete Connection without claiming
  // anything the store will act on.
  run(() => update({id: current.id, hasPassword: current.hasPassword, tags: current.tags, ...value}))
}

function confirmDelete() {
  confirmingDelete.value = false
  const current = props.connection
  if (current) run(() => remove(current.id))
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <p
      v-if="isUp"
      class="m-0 rounded-lg bg-canvas p-3 text-xs leading-relaxed text-ink-muted shadow-neu-in-sm"
    >
      This tunnel is running. Stop it before saving changes or deleting the connection.
    </p>

    <p
      v-if="error"
      role="alert"
      class="m-0 flex items-start gap-2 rounded-lg border border-danger/40
             bg-danger-wash p-3 text-xs leading-relaxed text-danger"
    >
      <WarningCircle :size="16" weight="fill" class="mt-px shrink-0"/>
      {{ error }}
    </p>

    <ConnectionForm
      :initial="connection"
      :initial-tags="initialTags"
      :submit-label="connection ? 'Save' : 'Create'"
      :is-saving="isSaving || isUp"
      @submit="handleSubmit"
      @cancel="emit('cancel')"
    />

    <!-- Kept apart from Save and Cancel so the destructive action is never
         the one a hurried click lands on. -->
    <div v-if="connection" class="flex flex-col gap-2 rounded-2xl p-4 shadow-neu-in-sm">
      <h3 class="m-0 text-sm font-semibold text-ink">Delete connection</h3>
      <p class="m-0 text-xs leading-relaxed text-ink-muted">
        Removes the profile and its saved password. Its tags stay.
      </p>
      <Button
        variant="danger"
        class="self-start"
        :disabled="isUp || isSaving"
        @click="confirmingDelete = true"
      >
        <Trash :size="16" weight="bold"/>
        Delete
      </Button>
    </div>

    <ConfirmDialog
      v-if="confirmingDelete && connection"
      title="Delete connection"
      :message="`Delete connection '${connection.label}'? This can't be undone.`"
      @confirm="confirmDelete"
      @cancel="confirmingDelete = false"
    />
  </div>
</template>
