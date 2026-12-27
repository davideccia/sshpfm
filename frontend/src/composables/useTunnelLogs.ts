import {reactive} from 'vue'
import {ConnectionLogs} from '../../bindings/sshpfm/app'
import {Events} from '@wailsio/runtime'
import {TunnelLog} from '../../bindings/events'
import type * as tunnel from '../../bindings/sshpfm/internal/tunnel/models'

const MAX_LINES = 300

// Wraps each line with a stable id so `v-for` can key on it instead of
// array position: lines are trimmed from the front once MAX_LINES is
// exceeded, which would otherwise shift every remaining index.
export interface LogEntry {
  seq: number
  line: tunnel.LogLine
}

const state = reactive({
  // Keyed by connection id. A connection with no entry has never been
  // fetched or streamed to yet.
  logs: {} as Record<number, LogEntry[]>,
})

let nextSeq = 0

let subscribed = false

function push(id: number, line: tunnel.LogLine) {
  const lines = state.logs[id] ?? (state.logs[id] = [])
  lines.push({seq: nextSeq++, line})
  if (lines.length > MAX_LINES) lines.splice(0, lines.length - MAX_LINES)
}

function subscribeOnce() {
  if (subscribed) return
  subscribed = true
  // The payload is app.go's TunnelLogEvent, typed through the event's
  // registration in main.go.
  Events.On(TunnelLog, ({data: event}) => {
    push(event.id, event.log)
  })
}

/**
 * Fetches a connection's log history from the backend, replacing whatever
 * is held locally. Used to backfill lines emitted before a log panel was
 * open to receive the live stream.
 */
async function load(id: number): Promise<void> {
  try {
    state.logs[id] = ((await ConnectionLogs(id)) ?? []).map(line => ({seq: nextSeq++, line}))
  } catch {
    // Leave whatever was already streamed in; a failed backfill should not
    // blank out lines the panel already has.
  }
}

function logsOf(id: number | null): LogEntry[] {
  if (id === null) return []
  return state.logs[id] ?? []
}

export function useTunnelLogs() {
  subscribeOnce()
  return {
    load,
    logsOf,
  }
}
