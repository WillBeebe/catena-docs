# AGENTS.md — `catena-docs`

`catena-docs` (`github.com/WillBeebe/catena-docs`) hosts public guides, independent website modules, historical plans, and audit logs split out of active Catena leaf repositories.

## Rules

- **Go + Fari only (no new Python):** Never create new `.py` files or inline `python3` blocks in this repository.
- **Public-repo hygiene:** This repository is **public**. Never copy documents from private repositories (such as `origin-comlink`), credentials, internal hostnames, internal model codenames, or local filesystem paths here.
- **Preserve provenance:** Group documents under `<source-repo>/` preserving relative subdirectory paths from each source repository's `docs/` tree.
