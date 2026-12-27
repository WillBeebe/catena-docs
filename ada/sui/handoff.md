# Implementing Sui · swarm handoff

[Design](README.md) · [Normative protocol](protocol.md) · [Acceptance suite](conformance.md) · [Work queue](tasks.json) · [Restart scenario](restart.json)

**Deliverable:** an opt-in, independently reviewed Ada implementation. This directory contains a design, not active tasks, tested software, an experiment allocation or permission to release. Code belongs in Ada and its approved public adapters. Keep the specification here, grouped by source project.

## Coordinator brief

> Build Sui, Ada's model-independent, evidence-backed self projection. First demonstrate a cold restart with a different model, one corrected claim, an outstanding duty and an uncertain effect. Keep live authorization, budget, disclosure, experiment control and dispatch outside Sui. Implement the work queue against settled public interfaces. Do not replace the current memory or obligation stores. Stop an unsafe branch; continue independent work. Return tests, evidence and rollback steps, not an activation.

1. Read the four Markdown documents and both JSON files. The protocol defines semantics. The queue specifies dependencies, scope proposals and minimum reviewers, **not** a direct scheduler payload. Materialize named tasks and reviewer identities only in the destination scheduler. If the files disagree, stop the affected packet and propose a correction.
2. Inspect active leases, local instructions, versions, nested modules and dirty paths. Record exact approved baselines. Resolve concurrent integration work before assigning writes. Tatrix, Eventum, conversation and storage implementations may have advanced. Use accepted interfaces or fixtures; do not assume unfinished upstream changes are available. Do not touch private data, operator environments or unrelated applications.
3. Reserve exact source and test paths before dispatch. Scopes are relative to the Ada repository unless stated otherwise. Work in isolated patches if needed. One author owns each file. The integrator owns shared CLI registration, root module pins, generated manifests and CI integration. Shared fixtures and contract changes require a new dependency or explicit handoff. Never revert another author's work.
4. Use independent reviewers. Critical identity, publication, audience, authority, rollback and qualification packets need two independent reviewers from different model families where supported; implementation authors cannot certify their own work. Schedule by dependencies and available slots, not by chapter number. Never reduce quorum to unblock a task.
5. Use Go and checked Fari 5 policies. No new Python, hand-edited generated files, live network calls, model-provider credentials, traffic changes, paid trials, private fixtures, unapproved pushes, releases, or autonomous actions. The plan authorizes none of them. Tests run locally with synthetic inputs. A separately authorized, isolated two-host drill is a later gate.

### Ready sets and integration gates

| Earliest group | Packets | Result |
| --- | --- | --- |
| Baseline | B0 → S0 | Establish identity, scope, ownership and test oracle. |
| Foundations | S1a, S1b, S4, S8 | Independent cuts, persistence, duty links and behavioral boundaries against S0 types. |
| Meaning | S2, S9 when their respective prerequisites clear | Compute claims and affected sets. In parallel, attempt optional fenced-writer qualification. |
| Readings | S3 → S5a → S5b | Reconstruct competence, deliver a bounded self reading and expose read-only inspection. |
| Local gate | Q0 | Reproduce continuity, correction, false-authority and loss scenarios without a reasoning call. |
| Development | S6 → S7 → I1 | Only after Q0, add bounded questions and an observation-only Tatrix bridge. Integrate them in a separate local candidate. |
| Acceptance | Q1 → Q2 when shared-backend evidence exists | Q1 qualifies local modes. Q2 independently qualifies distributed publication. |

Work can proceed locally when the shared storage gate is blocked. **Q1 never depends on S9.** Keep multi-host publication disabled until Q2 passes. If no approved Tatrix interface exists, Q0 can still deliver the read-only core. Neither a blocked nor a simulated result satisfies a downstream dependency.

## Packets and file boundaries

### B0 · Rebaseline without edits

Capture the Ada, Mater, pgwire and optional adapter commits; Go and Fari versions; selected modules; supported platforms; dirty path owners; current tests and baseline timings. Check existing memory isolation, wake budget, revocation, effect recovery and late completion behavior. Inventory the concrete approved source boundaries and maximum data budgets. Verify the fixture can be represented without placing private or fake source records in a live store. Freeze benchmark sizes and ceilings. Establish scope and non-goals before editing.

### S0 · Identity, scope and schema contract

Introduce immutable subject, lineage, incarnation, configuration, scoped handles, source references, seven facet keys, head metadata, feature flags and diagnostic classes. Freeze v1 canonical field order, value types, reference semantics, wire limits and extension policy. Define read-only ports separately from trusted publication. Implement the test-only loader for [the restart scenario](restart.json). Add a dependency test that prevents imports in the wrong direction. Deliver small Go examples of process-only change, model-only change, delegation and permanent fork. Do not depend on any specific provider.

### S1a · Evidence ingestion and deterministic generation

Use the real approved memory interfaces to collect scoped source cuts. Create the pure facet reducer registry and canonical encoder. Implement per-source snapshot boundaries, placement precedence, missing-source reasons, current configuration binding, correction and dependency references, full rebuild and incremental comparison. Publish golden bytes for normalized source sets and semantic versus publication digests. Empty facets must report coverage rather than imply false measurements. No mutable global cache.

### S1b · Single-host publication and restart

Implement immutable object staging, verified manifest, durable intent, bounded local writer, atomic head switch, read-back, rejection of broken parents and recovery quarantine. No direct database driver in the reducer. Prove exactly one complete local successor or an explicit hold between every pair of persistence steps. Add cold-open, orphan reclamation, history limits, retention, rollback-as-successor and safe-disable drills. Keep all writes to test state directories. The shared backend is separate.

### S2 · Claim graph and correction semantics

Implement typed predicates, the three independent status axes, provenance, contradictory findings, explicit correction chains, versioned support edges and scoped reverse dependencies. Compare with a simple full-rebuild oracle. Use the existing Vestigium API behind a reader port where appropriate. Do not tie correctness to the availability of an external daemon. Suppress stale or revoked derivatives immediately; do not substitute a scheduled recheck for known freshness. Return a bounded upstream explanation, including contrary evidence where permitted.

### S3 · Competence and current constraints

Key competence by measured conditions. Deduplicate terminal outcomes. Pin applicability dimensions and evaluator versions. Implement fallbacks, limitations, evidence age, comparable cohorts and the five separate capability questions. Read availability and affordability from owner observations with expiry. Preserve `recheck_required` even in a historical success case. Demonstrate a model-dependent skill becoming unknown and an independently implemented parser remaining valid.

### S4 · Intentions and operational truth

Link assigned, standing and proposed objectives to source-native records. Implement read-only adapters for a scoped ledger, outbox, pending operations, vetoes, current holds and host-state revision. A wake is not a duty. Check exact identity and freshness at each join. If the available ledger cannot isolate an audience, return unavailable. Exercise correction and receipt mismatches, missing outcome, rollback, and two live checkpoints. Do not dispatch, reserve, close or retry anything.

### S5a · Reading safety and first wake

Compose the seven facets with current operational truth via the existing Ada/Mater fenced projection lifecycle. Use one scoped invalidation subscription and bounded, immutable values. Honor disclosure both before materialization and at output admission. Include mandatory facts before optional context, propagate revocation to derived outputs and test detach on every shutdown path. Implement six reading profiles and deterministic structured output. Confirm taskless profiles never expand task scope. Fail a mandatory overflow, do not clip it.

### S5b · Operator inspection and counterfactuals

Implement the proposed `ada self` command family as a read-only adapter over S5a, initially in isolated command handlers. The integrator owns existing entry-point edits. Offer structured output and an equivalent human rendering. Provide `why`, `explain`, `history`, `diff`, `coverage`, `conflicts` and the three simulation inputs from the design. Filter both sides before comparing; use a disposable overlay for simulations. Prove no new head, effect, experiment, lease or budget mutation from a command. Keep the prior Ada first-wake path available. Before the development reader is integrated, expose a typed `unavailable` coverage reason for that facet, never an empty success or a fabricated result.

### S6 · Reflection and the question frontier

After Q0 only. Implement threshold, cooldown, evidence deduplication, relevance, scope, recursion and budget policies in Fari 5. Use the existing durable event mechanism solely to request work on affected subjects; no continuous scan. Persist bounded unresolved questions and proposal dispositions, not private reasoning. Default to deterministic evaluation and abstention; test optional reasoning through scripted providers only. Repeated proposals do not increase evidence, trigger reflection or create work. No auto-enrollment.

### S7 · Development record and Tatrix bridge

Consume independently verified experiment outcomes through an approved, versioned read port. Cover standalone evaluator receipts as well as managed Nectere cohorts. Preserve failures, abstentions, control changes, holdout identity, no-win expiry, withdrawal and supersession. A source adapter may surface a proposed study specification for human review, but must not call launch, takeover, evaluation-with-apply or rollback. Show a narrowed finding, an owner-reported adoption, then model replacement and revalidation. If an upstream study interface is unsettled, publish its contract gap rather than writing a second controller.

### S8 · Relationships, charter and portability

Implement the relationship facet and approved character and charter references. Expose only permitted facts, distinguish explicit preferences from inferred habits, and apply corrections. Create two different scripted reading consumers. They may express the same content differently but may not add claims, authorize actions or claim personal recollection from absent context. S8 supplies contracts and fixtures; Q0 and Q1 run them on the full reading path. No provider training or mandatory persona prompt.

### S9 · Distributed incarnation safety

Depend on an accepted, versioned Mater/pgwire storage boundary. Prove the storage contract before binding to it. Bind owner epoch and expected parent to one conditional authority transition or a demonstrably serialized owner service. Test expiry, concurrent handoff, duplicate operation, acknowledgement loss, stale process restart and competing partitions. Keep authority over actual work separate. A file lock, separate owner check or memory-only fake cannot satisfy this gate. Return `blocked` if no shared backend can meet the contract; never substitute silent last-write-wins.

### Q0 · Local inspection candidate

Integrate approved patches, register read-only commands behind opt-in, run the first-wake comparison in shadow mode and produce a trace for demonstrations A, B, C and E. No proposal journal or background model calls. Prove the old path still works after disabling Sui. If Q0 fails, hold reflection and experimentation. A passing Q0 may be handed off independently as the minimal useful implementation.

### I1 · Integrate optional reflection and development

The integrator, not the independent qualifier, assembles S6 and S7 against the accepted Q0 candidate. Wire a single bounded event consumer, the host-owned proposal journal and the development facet at the composition root. Own any shared registration, manifest or CI edits here. Keep ingestion of verified study evidence distinct from generation of questions, with independent default-off switches. An operator must be able to inspect previous evidence with reflection disabled. Run the same fixture in all four combinations of switches. Confirm that an unanswered question cannot trigger itself, an imported result cannot trigger a launch, and disabling both restores Q0 output without dropping a live duty or resurrecting withdrawn evidence. Deliver a frozen candidate and reproducible inputs to Q1.

### Q1 · Local development candidate

Rebuild I1 independently without changing its implementation, rerun A–E and C01–C18 plus C20–C22, and compare the previous local baseline. Exercise failures halfway through publication, revocation and rollback with newly written data. Include run evidence and exact limits. S9 code must remain excluded or disabled. Q1 does not establish cross-host safety, model quality, external access, or production readiness.

### Q2 · Distributed candidate

Using separately approved disposable hosts and storage, repeat C02, C11, C13, C18–C21 with concurrent publishers and failure injection. Verify ownership across partitions, failure during cutover, no simultaneous authoritative success, no revived access, and a safe return to one designated primary after drainage. If only one host is available, report local results separately and leave Q2 blocked. Do not publish, provision infrastructure or change live routing.

## Execution checks

Use the source repository's current instructions first. These examples assume the relevant code has been implemented and approved dependencies are cached. Run inside an isolated Ada checkout. No source edit in Catena Docs is required to execute them.

```sh
export GOWORK=off GOPROXY=off
make verify
make conformance
make adapters
go vet -mod=readonly ./...
go test -mod=readonly -race -shuffle=on -count=1 ./...
go test -mod=readonly -race -count=1 ./self/... ./adapters/self/...
```

Record test counts, actual package lists, platform, toolchain and any missing dependency. A passing empty package pattern is not a test. Run changed Fari policies through the approved pinned generator and check clean regeneration. Keep production, integration and test dependencies separate. Test extra nested modules explicitly. Do not edit a guard, turn off a test or substitute a volatile store to make a blocked gate green.

## Deliverable and rollback

Each packet returns a baseline commit, reviewed patch reference and exact paths, contract revisions, verification transcripts and fixture digests, expected versus actual outcomes by case, limitations, reviewer identities, failure replay and rollback steps. Use synthetic evidence. The coordinating report lists each packet as `pass`, `fail`, `blocked` or `not_run`, and distinguishes implemented behavior from proposals. The most restrictive failed gate governs release. A major design change goes back for review; no auto-approval from the task graph.

Disable in reverse order: stop new reflection inputs and drain owner-approved handoffs; stop shared publishers and prove one owner; close views and invalidate pending output; restore the previous checked reader or hold; retain history and live ledgers according to current policy. Never roll an external effect back by editing Sui history. Do not publish a release, change an experiment, or turn a feature on for real users without separate authorization.
