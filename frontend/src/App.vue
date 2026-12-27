<script lang="ts" setup>
import {ref, computed, watch, onMounted} from 'vue'
import {PhWarningCircle as WarningCircle} from '@phosphor-icons/vue'
import BrandLogo from './components/BrandLogo.vue'
import ConnectionBoard from './components/ConnectionBoard.vue'
import ConnectionPanel from './components/ConnectionPanel.vue'
import SettingsPanel from './components/SettingsPanel.vue'
import VaultGate from './components/VaultGate.vue'
import Drawer from './components/ui/Drawer.vue'
import {useConnections} from './composables/useConnections'
import {useTunnels} from './composables/useTunnels'
import {useVault} from './composables/useVault'
import type {TagRef} from './lib/tags'
import {StartupError} from '../bindings/sshpfm/app'
import type * as store from '../bindings/sshpfm/store/models'

const {connections, refresh} = useConnections()
const {init: initTunnels} = useTunnels()
const {status: vaultStatus, refresh: refreshVault} = useVault()

/**
 * What the drawer holds, if it is open. Only one thing at a time: a new
 * connection seeded with its group's Tags, an existing one by id, or
 * Settings.
 */
type Panel =
  | {kind: 'create', tags: TagRef[]}
  | {kind: 'edit', id: number}
  | {kind: 'settings'}

const panel = ref<Panel | null>(null)
const startupError = ref('')

const editing = computed<store.Connection | null>(() => {
  const p = panel.value
  if (p?.kind !== 'edit') return null
  return connections.value.find(c => c.id === p.id) ?? null
})

const drawerTitle = computed(() => {
  switch (panel.value?.kind) {
    case 'create':
      return 'New connection'
    case 'edit':
      return editing.value ? `Edit ${editing.value.label}` : 'Edit connection'
    default:
      return 'Settings'
  }
})

function startCreate(tags: store.Tag[]) {
  panel.value = {kind: 'create', tags: tags.map(t => ({id: t.id, label: t.label, color: t.color}))}
}

function startEdit(id: number) {
  panel.value = {kind: 'edit', id}
}

function closePanel() {
  panel.value = null
}

// A connection deleted while its drawer is open leaves nothing to edit.
watch(editing, (connection) => {
  if (panel.value?.kind === 'edit' && !connection) panel.value = null
})

// Every binding below the gate refuses to answer while the vault is shut,
// so the data load hangs off the transition into `unlocked` rather than
// off mount. That covers both unlocking and setting the password up.
watch(vaultStatus, async (status) => {
  if (status !== 'unlocked') return
  await refresh()
  await initTunnels()
})

onMounted(async () => {
  startupError.value = await StartupError().catch(e => String(e))
  if (startupError.value) return

  await refreshVault()
})
</script>

<template>
  <div class="flex h-screen flex-col bg-canvas">
    <!-- The board's top bar carries the wordmark once it is on screen, and
         the vault gate carries its own; this header only covers the state
         before either exists: startup failure. -->
    <header
      v-if="startupError"
      class="flex h-16 shrink-0 items-center bg-canvas px-4"
    >
      <h1 class="m-0 text-ink select-none">
        <BrandLogo class="h-11"/>
      </h1>
    </header>

    <p
      v-if="startupError"
      role="alert"
      class="m-8 flex items-start gap-2 rounded-lg border border-danger
             bg-danger-wash p-4 text-sm leading-relaxed text-danger"
    >
      <WarningCircle :size="18" weight="fill" class="mt-0.5 shrink-0"/>
      {{ startupError }}
    </p>

    <!-- `unknown` renders nothing: the gate would otherwise flash the
         setup form for a frame before the real state arrives. -->
    <VaultGate v-else-if="vaultStatus === 'unset' || vaultStatus === 'locked'"/>

    <template v-else-if="vaultStatus === 'unlocked'">
      <ConnectionBoard
        @create-connection="startCreate"
        @edit-connection="startEdit"
        @settings="panel = {kind: 'settings'}"
      />

      <Drawer v-if="panel" :title="drawerTitle" @close="closePanel">
        <SettingsPanel v-if="panel.kind === 'settings'" @imported="refresh"/>
        <!-- Keyed so switching from one connection to another, or to a new
             one, starts the form afresh. -->
        <ConnectionPanel
          v-else
          :key="panel.kind === 'edit' ? panel.id : 'new'"
          :connection="editing"
          :initial-tags="panel.kind === 'create' ? panel.tags : []"
          @done="closePanel"
          @cancel="closePanel"
        />
      </Drawer>
    </template>
  </div>
</template>
