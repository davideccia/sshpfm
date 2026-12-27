<script lang="ts" setup>
import {computed, ref, watch} from 'vue'
import {
  PhPencilSimple as PencilSimple,
  PhPlay as Play,
  PhStop as Stop,
  PhArrowSquareOut as ArrowSquareOut,
  PhTerminalWindow as TerminalWindow,
  PhWarningCircle as WarningCircle,
} from '@phosphor-icons/vue'
import Button from './ui/Button.vue'
import IconButton from './ui/IconButton.vue'
import StatusDot from './ui/StatusDot.vue'
import ConnectionLogPanel from './ConnectionLogPanel.vue'
import HostKeyDialog from './HostKeyDialog.vue'
import {useTunnels} from '../composables/useTunnels'
import type * as store from '../../bindings/sshpfm/store/models'

/**
 * One connection on the board, with everything that does not change its
 * settings: start/stop, open in the browser, the log, the host-key prompt.
 * Editing goes through the drawer, which is why it is only an event here.
 */
const props = defineProps<{
  connection: store.Connection
}>()

const emit = defineEmits<{
  edit: []
}>()

const {statusOf, stateOf, start, stop, openInBrowser, trustHostKey} = useTunnels()

const id = computed(() => props.connection.id)
const status = computed(() => statusOf(id.value))
const state = computed(() => stateOf(id.value))
// Connecting counts as up: a handshake that hangs has to be cancellable,
// so the button stays live and reads "Stop" from the first click onward.
const isUp = computed(() => state.value === 'active' || state.value === 'connecting')

const stateLabel = computed(() => {
  switch (state.value) {
    case 'active': {
      const n = status.value?.streams ?? 0
      return n ? `Active · ${n} stream${n === 1 ? '' : 's'}` : 'Active · idle'
    }
    case 'connecting':
      return 'Connecting…'
    case 'error':
      return 'Error'
    default:
      return 'Stopped'
  }
})

// Shown only while the tunnel is stopped on an untrusted host key.
const pendingHostKey = computed(() => status.value?.pendingHostKey ?? null)

// Closed by default so the board stays scannable; a failure opens it,
// since the log is where the reason is.
const showLogs = ref(false)
watch(state, s => {
  if (s === 'error') showLogs.value = true
}, {immediate: true})

function toggleTunnel() {
  if (isUp.value) stop(id.value)
  else start(id.value)
}
</script>

<template>
  <article
    class="flex min-w-0 flex-col gap-3 rounded-2xl bg-canvas p-4 shadow-neu-out"
    :aria-label="connection.label"
  >
    <div class="flex items-start gap-2">
      <div class="min-w-0 flex-1">
        <h3 class="m-0 flex items-center gap-2 text-sm font-semibold text-ink">
          <StatusDot :state="state"/>
          <span class="truncate" :title="connection.label">{{ connection.label }}</span>
        </h3>
        <p
          class="m-0 mt-1 truncate font-mono text-xs text-ink-muted"
          :title="`${connection.username}@${connection.host}:${connection.sshPort}`"
        >
          {{ connection.username }}@{{ connection.host }}:{{ connection.sshPort }}
        </p>
      </div>
      <IconButton
        label="Edit connection"
        :title="isUp ? 'Stop the tunnel before editing' : `Edit ${connection.label}`"
        :disabled="isUp"
        @click="emit('edit')"
      >
        <PencilSimple :size="16"/>
      </IconButton>
    </div>

    <div class="flex min-w-0 flex-wrap items-center gap-2 text-xs">
      <code
        class="max-w-full truncate rounded-lg bg-canvas px-2 py-1 font-mono text-ink-muted shadow-neu-in-sm"
        :title="`localhost:${connection.localPort} → ${connection.host}:${connection.remoteBindPort}`"
      >localhost:{{ connection.localPort }} → {{ connection.remoteBindPort }}</code>
      <span class="text-ink-muted">{{ stateLabel }}</span>
    </div>

    <p
      v-if="status?.error"
      role="alert"
      class="m-0 flex items-start gap-2 rounded-lg border border-danger/40
             bg-danger-wash p-2.5 text-xs leading-relaxed text-danger [overflow-wrap:anywhere]"
    >
      <WarningCircle :size="14" weight="fill" class="mt-px shrink-0"/>
      {{ status.error }}
    </p>

    <div class="flex items-center gap-2">
      <Button :variant="isUp ? 'secondary' : 'primary'" @click="toggleTunnel">
        <Stop v-if="isUp" :size="14" weight="fill"/>
        <Play v-else :size="14" weight="fill"/>
        {{ isUp ? 'Stop' : 'Start' }}
      </Button>

      <!-- Only meaningful once the tunnel is fully up: while connecting the
           browser would just land on a refused connection. -->
      <IconButton
        :label="`Open ${connection.label} in your browser`"
        :title="state === 'active'
          ? `Open http://localhost:${connection.localPort} in your browser`
          : 'Start the tunnel first'"
        :disabled="state !== 'active'"
        @click="openInBrowser(id)"
      >
        <ArrowSquareOut :size="16"/>
      </IconButton>

      <IconButton
        class="ml-auto"
        :label="showLogs ? 'Hide log' : 'Show log'"
        :pressed="showLogs"
        @click="showLogs = !showLogs"
      >
        <TerminalWindow :size="16"/>
      </IconButton>
    </div>

    <ConnectionLogPanel v-if="showLogs" :connection-id="id" :is-up="isUp"/>

    <HostKeyDialog
      v-if="pendingHostKey"
      :pending="pendingHostKey"
      @trust="trustHostKey(id)"
      @cancel="stop(id)"
    />
  </article>
</template>
