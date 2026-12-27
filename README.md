# lich bot catalog

The bot templates [lich](https://github.com/lichdotdev/lich)'s Marketplace › Bots lists, read from
`https://raw.githubusercontent.com/lichdotdev/bots/main/catalog.json`. A template becomes a bot's instructions and
routines on the computer of whoever uses it, so every change here is read by a person before it is merged.

## A template

| Field | What it is |
|-------|------------|
| `id` | unique, kept once published |
| `name`, `role` | the role is one line of at most 40 characters |
| `category` | the heading it is listed under |
| `line` | what it does, in one line |
| `look` | `king`, `smith`, `mage`, `scout`, `rogue`, `cleric`, `bard` or `druid` |
| `instructions` | the bot's `INSTRUCTIONS.md`, at most 8192 bytes |
| `routines` | at most 8: a `name`, a `prompt`, and either an `event` with its `filter` or a `clock` (`HH:MM`) with `days` (0 is Sunday) or `every` (minutes) |

Everything is in English. A template cannot carry a check command, an access switch, a secret, a model or a
provider: lich ignores such a field.

lich reads each template on its own and leaves out one that does not hold. `go test` checks the same rules here.
