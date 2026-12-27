# sshpfm

A desktop app that stores SSH port-forward profiles and opens them as local tunnels.

## Language

**Connection**:
A saved profile describing one local port forward: SSH host, credentials, remote and local ports.
_Avoid_: Profile, server, forward

**Tunnel**:
The live, running instance of a Connection, with a state (connecting, up, error, …). It is never persisted.
_Avoid_: Connection (when meaning the running thing), session

**Tag**:
A named, coloured label that the user attaches to Connections to organise them. A Connection can carry many Tags, and a Tag can exist with no Connection.
_Avoid_: Category, group, label (for the entity itself)

**Group**:
A section of the board holding the Connections whose Tag set is exactly the same: one Tag (a single group, which exists for every Tag), several (a combination), or none (Untagged). A Connection is in exactly one Group. Derived, never persisted.
_Avoid_: Category, folder, Tag (for the section itself)

**Search**:
The text typed in the top bar. It narrows every Group to the Connections whose label, host, username or a Tag label contains it, and hides the Groups left empty. Held in memory only.
_Avoid_: Filter, Tag filter
