import type * as store from '../../bindings/sshpfm/store/models'

/**
 * A section of the board. Connections are grouped by their exact Tag set,
 * so each one appears in exactly one group:
 *
 * - `single`: one Tag. Every Tag has one, even with no connection, because
 *   that is where the Tag is renamed, recoloured and deleted.
 * - `combo`: two or more Tags, created only while some connection carries
 *   exactly that set.
 * - `untagged`: connections with no Tag, shown only when there are some.
 */
export type ConnectionGroup = {
  key: string
  kind: 'single' | 'combo' | 'untagged'
  tags: store.Tag[]
  connections: store.Connection[]
  /** Connections in the group before a search narrowed `connections`; set by `filterGroups`. */
  unfilteredCount?: number
}

/**
 * Groups `connections` in display order: single-Tag groups in `tags` order
 * (the store sorts them by label), then combinations by size and label,
 * then the untagged group. A connection's own `tags` arrive sorted by label
 * too, which keeps a combination's chips in a stable order.
 */
export function groupConnections(connections: store.Connection[], tags: store.Tag[]): ConnectionGroup[] {
  const singles = new Map<number, ConnectionGroup>()
  for (const tag of tags) {
    singles.set(tag.id, {key: `tag-${tag.id}`, kind: 'single', tags: [tag], connections: []})
  }
  const combos = new Map<string, ConnectionGroup>()
  const untagged: store.Connection[] = []

  for (const c of connections) {
    const own = c.tags ?? []
    if (own.length === 0) {
      untagged.push(c)
    } else if (own.length === 1) {
      const tag = own[0]
      // The Tag list and the connection list reload together, but a Tag
      // missing from the former must not drop the connection off the board.
      let group = singles.get(tag.id)
      if (!group) {
        group = {key: `tag-${tag.id}`, kind: 'single', tags: [tag], connections: []}
        singles.set(tag.id, group)
      }
      group.connections.push(c)
    } else {
      const key = `combo-${own.map(t => t.id).sort((a, b) => a - b).join('-')}`
      let group = combos.get(key)
      if (!group) {
        group = {key, kind: 'combo', tags: own, connections: []}
        combos.set(key, group)
      }
      group.connections.push(c)
    }
  }

  const comboLabel = (g: ConnectionGroup) => g.tags.map(t => t.label).join(' + ')
  const sortedCombos = [...combos.values()].sort((a, b) =>
    a.tags.length - b.tags.length
    || comboLabel(a).localeCompare(comboLabel(b), undefined, {sensitivity: 'base'})
  )

  const groups = [...singles.values(), ...sortedCombos]
  if (untagged.length > 0) {
    groups.push({key: 'untagged', kind: 'untagged', tags: [], connections: untagged})
  }
  return groups
}

function matches(c: store.Connection, needle: string): boolean {
  return [c.label, c.host, c.username, ...(c.tags ?? []).map(t => t.label)]
    .some(value => value.toLocaleLowerCase().includes(needle))
}

/**
 * Narrows every group to the connections matching `query` (label, host,
 * username or a Tag label) and drops the groups left empty, including the
 * empty single-Tag ones. An empty query returns `groups` untouched.
 */
export function filterGroups(groups: ConnectionGroup[], query: string): ConnectionGroup[] {
  const needle = query.trim().toLocaleLowerCase()
  if (!needle) return groups
  return groups
    .map(g => ({...g, unfilteredCount: g.connections.length, connections: g.connections.filter(c => matches(c, needle))}))
    .filter(g => g.connections.length > 0)
}

/**
 * The count shown in a group's header: `{n} connection(s)`, the connections
 * shown in the group. A single-Tag group holds only the connections carrying
 * that Tag alone, so when the Tag also sits in combinations it appends
 * `+{k} in combinations` (k = the Tag's `connectionCount` minus the group's
 * own connections), e.g. `0 connections +3 in combinations`; otherwise a Tag
 * used only elsewhere would read as unused. Combination and untagged groups
 * show the plain count.
 *
 * k is measured against `unfilteredCount` when a search narrowed the group
 * (`connections` is then a subset, and subtracting it would count the hidden
 * exact matches as combinations). A missing `connectionCount` yields no suffix.
 */
export function groupCountLabel(group: ConnectionGroup): string {
  const n = group.connections.length
  let label = `${n} ${n === 1 ? 'connection' : 'connections'}`
  if (group.kind === 'single') {
    const total = group.tags[0]?.connectionCount
    const elsewhere = total === undefined ? 0 : Math.max(0, total - (group.unfilteredCount ?? n))
    if (elsewhere > 0) label += ` +${elsewhere} in combinations`
  }
  return label
}
