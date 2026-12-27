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
    .map(g => ({...g, connections: g.connections.filter(c => matches(c, needle))}))
    .filter(g => g.connections.length > 0)
}
