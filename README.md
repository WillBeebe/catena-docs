# Catena Docs

Archived long-form documentation, historical phase plans/runs, and audit records migrated out of active [Catena](https://github.com/WillBeebe/catena) leaf repositories. Active CI-pinned documents, release-bundled guides, root READMEs/AGENTS/ROADMAPs, and site-linked references remain in their respective code repositories.

> [!NOTE]
> Relative links inside archived files refer to paths in their originating repository unless otherwise updated.

## Designs for implementation

| Source repository | Design | Implementation handoff |
| --- | --- | --- |
| [Ada](https://github.com/WillBeebe/ada) | [Sui: Ada's persistent self-model](ada/sui/README.md) — seven faculties, model-independent continuity and a strict separation between description and authority. | [Protocol](ada/sui/protocol.md) · [Conformance](ada/sui/conformance.md) · [Swarm runbook](ada/sui/handoff.md) · [Task graph](ada/sui/tasks.json) |

## Contents

| Directory | Source repository | Migrated documents |
| --- | --- | --- |
| `cogitamus/` | [`WillBeebe/cogitamus`](https://github.com/WillBeebe/cogitamus) | `resilient-intelligence/` design, architecture, protocol, and roadmap docs. |
| `nectere/` | [`WillBeebe/nectere`](https://github.com/WillBeebe/nectere) | `fari-decisions.md`, `fari-decisions/`, `plans/outcome/`, archived `plans/*.md`, `plans/nectere-extensions-profiles.patch`, `context-elasticity.md`, `crossover.md`, and `graph-planning-shadow.md`. |
| `fari/` | [`WillBeebe/fari`](https://github.com/WillBeebe/fari) | Historical phase plans/runs (`phase5`–`phase11`), `plan.md`, `dialects.md`, `evidence.md`, `replication.md`, `reproduce.md`, `results.md`, and `transfer.md`. |
| `nexum/` | [`WillBeebe/nexum`](https://github.com/WillBeebe/nexum) | `ECOSYSTEM_ROADMAP.md`, `wire-contract.md`. |
| `comlink/` | [`WillBeebe/comlink`](https://github.com/WillBeebe/comlink) | `ADDRESS_BOOK.md`, `BETA_RELEASE.md`. |
| `memoria/` | [`WillBeebe/memoria`](https://github.com/WillBeebe/memoria) | `experiments.md`. |

## Exclusions & Pending Migrations

- **`origin-comlink/docs`:** Excluded — `WillBeebe/origin-comlink` is a private repository and `catena-docs` is public.
- **`eventum/docs`:** Deferred until the in-flight Eventumd swarm in `WillBeebe/eventum` completes.

## Sites

[`sites/`](sites/README.md) is a pilot for hosting Catena websites here, starting with Vestigium.

## License

Apache-2.0 (see [LICENSE](LICENSE)).
