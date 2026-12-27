import {reactive, toRefs} from 'vue'
import {CreateConnection, ListConnections, UpdateConnection, DeleteConnection} from '../../bindings/sshpfm/app'
import type * as store from '../../bindings/sshpfm/store/models'
import {refreshTags} from './useTags'

/**
 * What the form produces. `id` is assigned by the backend, and
 * `hasPassword` and `tags` are read-only reports from the store — the form
 * sends the password itself in `password`, or null to leave the stored one
 * alone, and the full Tag set in `tagIds` plus `newTags`.
 */
export type ConnectionDraft = Omit<store.Connection, 'id' | 'hasPassword' | 'tags'>

const state = reactive({
  connections: [] as store.Connection[],
  isLoading: false,
  error: '',
})

async function refresh() {
  state.isLoading = true
  try {
    state.connections = (await ListConnections()) ?? []
    state.error = ''
    // Saving a connection can create Tags, and a Tag rename shows up on
    // every chip, so the two lists are always reloaded together.
    await refreshTags()
  } catch (e) {
    state.error = String(e)
  } finally {
    state.isLoading = false
  }
}

/*
 * The mutations hand their errors straight to the caller, which shows them
 * beside the form. state.error is kept for refresh alone, so the board's
 * banner does not repeat a message the drawer already shows.
 */
async function create(connection: ConnectionDraft): Promise<number> {
  const id = await CreateConnection({id: 0, hasPassword: false, tags: [], ...connection} as store.Connection)
  await refresh()
  return id
}

async function update(connection: store.Connection): Promise<void> {
  await UpdateConnection(connection)
  await refresh()
}

async function remove(id: number): Promise<void> {
  await DeleteConnection(id)
  await refresh()
}

export function useConnections() {
  return {
    ...toRefs(state),
    refresh,
    create,
    update,
    remove,
  }
}
