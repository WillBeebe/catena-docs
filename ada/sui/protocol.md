# Sui v1 · Projection and reading protocol

[Design](README.md) · [Conformance](conformance.md) · [Handoff](handoff.md)

This is an implementation specification, not an assertion that these types already ship. **Must** denotes a release condition. The API notation describes proposed Go shapes, not ready-to-compile code. Every fixture in this directory is synthetic. No example is a grant.

## Trust and ownership

A trusted Ada host binds an identity, a source manifest, a disclosure scope, an approved policy revision and finite limits. It alone supplies the clock, current configuration, current ledger and identity of the caller. An adapter may read its own authorized source; it must not widen the caller's audience. Sui is a projection consumer. The reasoning model receives a bounded value, never a handle to a store or lifecycle controller.

| Owner | Import into Sui | Never infer |
| --- | --- | --- |
| Ada / Mater memory | Pinned, attributed records, correction chain, access labels, scoped revocation, manifest and coverage | Quote is true, permission to transmit, or live duty from a historical index |
| Ada obligation owner, Eventum, Nexum | Current duty, stop, operation disposition, typed receipt references and explicit links | Delivery equals review, timeout equals absence, or proposed work is owed |
| Nectere, Fides, Speculum | Runtime configuration, work outcomes, disclosed history, method-specific evidence | History grants standing; identical builds mean correct behavior |
| Vestigium | Affected dependencies and required freshness checks | Authorization to run a pipeline |
| Memoria, Cogitamus | Isolated advisory hints with source, population and pin | Observation, ground truth, policy or independent replication |
| Tatrix | Frozen evaluator/arm references, panel, eligibility, observation counts, disposition and rollback links | Synthetic success means production benefit; recommendation means adoption |
| Fabrica and host inventory | Scoped capacity and availability at a known time | A reservation or access grant |
| Comlink, Posta and Ada Conversation | Permitted, minimal interaction metadata or operator declarations | Transcript retention, reachability, contact consent or correspondence outside the original scope |

**Prohibited coupling:** no Sui import in an authorization or settlement package, no effectful host interfaces in the pure reducer, no Sui writer accessible from model tools, no direct runtime dependency on Labs. Never introduce duplicate domain tables for assignments, grants, budgets, study state or effects. The host may correlate *explicit* native references for explanation. Missing joins are unknown, not guessed from names or timing.

## Package boundaries

Proposed home in the [Ada module](https://github.com/WillBeebe/ada), not here:

```text
self/                        Go package self; product name Sui
  identity.go                Subject, incarnation, lineage and configuration
  generation.go              Facet references, build cut and logical digests
  claim.go                   Typed propositions, revisions and evidence
  intention.go               Goals, plans and owner-provided links
  capability.go              Applicability and outcome counts
  relationship.go            Scoped facts and attributed preferences
  operational.go             As-of observations and fresh overlay types
  development.go             Historical change records
  question.go                Gaps and resolution proposals
  projection.go              Pure build, validation and comparison
  invalidation.go            Dependency keys and affected-set computation
  reading.go                 Audience projection and mandatory budget
  explain.go                 Why, diff, history and simulation
  reflection.go              Bounded proposal validation; no model I/O
  store.go                   Narrow immutable object and head contracts
  internal/                  Fari 5 source and generated policy packages
adapters/self/               Host-owned readers and storage implementations
  memory/  operational/  vestigium/  tatrix/  capability/  relationship/
cmd/ada/                     Bind trusted inputs; read-only operator surfaces
```

`self` must not import the root `ada` package if Ada uses `self`. The Ada composition root maps [MemoryHost](https://github.com/WillBeebe/ada/blob/70ad3abebd817bdea1736a749f7266c7697b6286/memory_host.go) and [fenced views](https://github.com/WillBeebe/ada/blob/70ad3abebd817bdea1736a749f7266c7697b6286/view.go) to narrow ports. Extend Ada at the root to connect its unexported `newView` and invalidation hooks, or use Mater's public fenced projection directly behind the same lifecycle tests. Do not clone `View` or reuse the release-specific `ada.Claim` as a general proposition. `ada.NewReadingView` is not a generic Sui constructor.

Use Go for adapters, sorting, bounded storage, orchestration and tests. Use checked Fari 5 for closed decision tables: admissible provenance, claim status, compatibility masks, goal transitions, optional item order, question eligibility, invalidation and fail-closed verdicts. Pin the compiler and policy outputs. Build differential fixtures before swapping policy implementations. Never hand-edit generated code. Do not require a foundation model for replay.

## Identity and scopes

1. `Subject = (tenant, subject)` must equal `memory.Engine.Identity()` and the approved manifest. `Lineage` records creation and any permitted origin reference. The host allocates subject IDs. Never reuse an ID for a permanent fork.
2. `Incarnation = (instanceID, predecessor?, role, configRef, startedAt)` is a host record. A process restart changes `instanceID`; a provider swap changes `configRef`; neither implicitly creates a new subject. Roles are primary, standby, delegated or speculative. Only a separately authorized primary may attempt publication. Role text itself proves nothing.
3. `Audience = (tenant, subject, principal, conversation, purpose, task)` is the exact [Mater tuple](https://github.com/WillBeebe/mater/blob/b2fd4b5bf56ce565a4882489d423b7503e3ec91d/memory/types.go#L104-L132). Bind before retrieval, not after summarization. Missing mandatory fields fail. Task-scoped reads require a task. If a host supports a taskless subject reading, give it an explicit profile and source set; empty task never means all tasks. No model-provided audience selectors.
4. Partition each persisted generation by subject **and** an approved visibility partition. V1 uses the exact `Audience.Key()` for audience-derived data. A host-owned identity record can be referenced by multiple partitions through explicit projection. Do not union per-conversation data into a global self dossier. Cross-conversation continuity comes only from separately authorized subject facts; materialize a permitted scoped source for each destination. No copying private dialogue, IDs, counts or digests between audiences.
5. A publication fence applies to one mutable head. An independent host ownership decision governs who can publish for the subject. Do not infer global exclusivity from a per-partition lease. With multiple writers require a single owner service that serializes subject handoff and guards publication, or co-locate the subject owner epoch and partition pointer map in one bounded conditional record. No cross-key check-then-write. If neither is available, stay single-host and block takeover.

## Data model

Each type has an explicit schema version. `Ref` is an opaque, scoped identifier plus revision and content digest; it is never a bearer credential. All fields below are required unless marked `?`. Empty lists are explicit. Dates are UTC. Validate field lengths, types and admitted predicates before allocating derived state. Reject duplicate or unknown fields and unknown enum values. Preserve source-native identifiers as values, not paths.

```text
SourcePin      = sourceID, placement, lineage, role, schema, epoch?, boundary,
                 revision, digest, required, coverage
Cut            = subject, partition, approvedManifestDigest, memoryPin,
                 policyRevision, disclosureRevision, configRef,
                 asOf, sourcePins[], revocationWatermark
EvidenceRef    = owner, recordID, revision, digest, methodRef?, attribution,
                 occurredAt, scopeRef, labelRefs[], correctionHead?
FacetRef       = kind, schema, logicalDigest, objectRef, inputDependencies[]
Generation     = schema, subject, partition, sequence, generationID, parentID?,
                 logicalDigest, cut, facets[7], coverage[], conflicts[],
                 sourceIndexRef, evaluatorVersion, publicationOperation
HeadValue      = subject, partition, generationID, sequence, logicalDigest,
                 ownerEpoch, publicationOperation, parentID?
ReadingBinding = audience, profile, generationID, memoryPin, policyRevision,
                 disclosureRevision, revocationWatermark, ledgerCheckpoint,
                 currentConfigRef, hostStateRevision, validUntil, limits
Reading        = binding, required[], optional[], unavailable[], truncatedOptional
```

`asOf` is an explicit evaluation boundary, not the builder's wall clock. Source dates and expiry cutoffs affect meaning. Attempt timestamps, trace IDs, page size and incidental worker scheduling do not. `generationID` identifies a publication in its lineage, not just its content. Equal content may recur after a rollback. `revocationWatermark` must include a durable host revision or digest of the applicable current denial set; a process-local subscription epoch alone is insufficient across restarts.

| Facet | Minimum typed content | Dependencies that must be declared |
| --- | --- | --- |
| Identity | Subject, lineage ref, charter and character revisions, current configuration reference | Host identity/config records and approved declaration heads |
| Knowledge | Applicable claim revisions, support and contrary refs, coverage and dependency edges | Pinned observations, correction heads and method versions |
| Intentions | Objective ID, kind, reason, priority source, owner refs, proposal state and explicit plan/task links | Objective declarations and historical links; live duty status is overlaid |
| Capabilities | Configuration-specific competence buckets, limitations, dated cost/latency estimates and fallbacks | Definition, evaluation cohort, method, profile components and relevant constraints |
| Relationships | Attributed role, preference kind, explicit source, permitted interaction refs and uncertainty | Exact audience, declarations, disclosure labels and corrections |
| Operations | Dated source health and configuration observations, unresolved references and missing coverage | Observed boundaries; not a second operational ledger |
| Development | Previous and next claim refs, change reason, trial/holdout and adoption or withdrawal refs | Experiment evidence, independent decisions and configuration changes |

Questions and proposals are a separate bounded **input journal**, not an eighth faculty or a private task queue. Derive open-question views from admitted entries and subsequent resolution records. Persist only permitted facts, dependencies and structured proposals. Source owners retain raw evidence and all rights to withdraw it. No raw prompts, transcripts, audio, credentials, private keys or internal reasoning traces in Sui objects, logs or fixtures.

### Claims and revision

```text
Claim = id, revision, subject, predicate, typedValue, scopeRef,
        origin, finding, currency, validFrom, reviewAfter?, methodRef?,
        supporting[], contrary[], dependsOn[], supersedes?, coverage
```

Use `self.Claim` with a versioned predicate registry, not arbitrary prose or an open-ended value map. Example keys: `review.independence`, `skill.demonstrated`, `preference.declared`, `strategy.limited`. Each predicate declares its value shape, required method, applicability dimensions, evidence roles and freshness test. `origin` is observed, reported, inferred or hypothesized. `finding` is unknown, supported, verified, disputed or refuted. `currency` is current, stale or superseded. All three axes are shown in explanations. Revoked data is removed from the reading, **not** rendered as a status that reveals it existed.

| Input | Required transition |
| --- | --- |
| A speaker asserts a fact | Record who reported it. Proof that the utterance happened is not verification of its content. |
| A deterministic derivation cites valid facts | Create an inferred claim with explicit dependencies. Record the policy revision. |
| A model proposes an explanation | Record a hypothesis only. Exclude it and its own descendants from independent support. |
| A named method returns admissible independent evidence | Create a new finding with method, controls and cohort. An advisory record itself cannot be converted to evidence. |
| Credible, unresolved contrary evidence | Mark disputed; do not pick the newest timestamp or average incompatible scopes. |
| Counterevidence meets the predicate's rejection rule | Record a refutation, its scope and its witnesses. Preserve the old revision subject to retention. |
| Required support expires, changes configuration or is corrected | Make the affected current use stale or unknown before any reuse. Reassess the reverse dependency closure. |
| A valid replacement references the prior head | Preserve a single predecessor chain per record and scope. Reject forks, gaps or cycles until resolved by the owner. |

Keep separate edges for `dependsOn`, `supersedes`, `contradicts`, `derivedFrom` and `motivates`. Only support dependencies form the acyclic evaluation graph. Store edges with pinned versions, not floating names. A correction chain is independently linear. Peer disagreement is not a source-placement fork: the former is a finding, the latter blocks publication when required. A duplicate identity with a changed body is a conflict, not additional evidence.

For an invalidation, suppress affected readings synchronously, then ask Vestigium or the deterministic dependency adapter for the affected set. Evaluate upstream first with stable ID tie-breaks. Publish only against the same pinned inputs; discard results overtaken by a newer revision. An unresolved dependency cannot silently count as valid. If the dependency index is inconsistent, invalidate the partition and rebuild from sources.

### Competence and applicability

The key is `(capability, workloadDefinition, modelProfile, policyProfile, toolProfile, environment, evaluationMethod, population)`. A method may explicitly declare a component irrelevant, for example the reasoning model for a deterministic parser. Unspecified compatibility is **not** transfer. Hold out a fresh cohort when changing applicability. Keep measurements for historical contexts intact.

Count at most once per `(owner, study, arm, assignment, terminalGeneration, evaluatorPin)` after checking assignment-time context, terminal disposition and source identity. Use the owner's actual stable key where available. Count eligible terminal observations as `pass + fail + abstain`; track missing, excluded, incomplete and late separately. Show numerator, denominator, unit, sampling window and test/production provenance. Never combine overlapping cohorts or count a duplicate receipt as independent support. If a source lacks stable identity, show the original aggregate with a coverage warning instead of adding it to another aggregate. Never map absence to zero success or all-success. Rates, if shown, must name their denominator and handle zero explicitly.

`availability`, `affordability` and `fit` are expiring observations or advice. `permission` is always `recheck_required` in a Sui answer. No eligibility score collapses the dimensions. An experiment can support a skill claim but cannot adopt a runtime policy. An adoption receipt can prove adoption but cannot prove superiority.

## Publication and recovery

### Build and compare

1. Host chooses an authorized audience partition, approved manifest, exact policy/configuration and explicit evaluation time. Capture the current head and owner epoch. Subscribe to scoped invalidations **before** loading. Compare epochs on both sides of subscription. Refuse missing identity or unknown required policy.
2. Acquire a repeatable cut **per source**. Use [Mater's snapshot contracts](https://github.com/WillBeebe/mater/blob/b2fd4b5bf56ce565a4882489d423b7503e3ec91d/memory/snapshot.go) for mutable sources. Preserve durable journal epochs and open-item revisit cursors; rescan replacement snapshots. No count-only boundary. A set of per-source cuts is not a distributed transaction. Require explicit causal references for cross-source joins; await missing prerequisites rather than inferring simultaneity.
3. Validate provenance, placement precedence, audience, corrections, record identity, freshness and dependencies. Required missing, inaccessible, inconsistent or revoked inputs block activation. Optional absence gets an explicit coverage reason and prevents unsupported conclusions. Do not continue serving a prior affected reading as current just because its replacement failed.
4. Compute pure facet outputs from normalized inputs. A facet can reuse bytes only for the same partition, schema, relevant input digests, policy and applicability window. Maintain reverse dependencies on sources, record revisions, access labels, claims and configuration dimensions. Run full rebuild as the reference oracle for every incremental test.
5. Validate candidate, compute digests, stage immutable objects and verify bytes before publishing a head. Recheck input pins, ownership, active policy and invalidation state; reject superseded builds. If a source can change outside this check, treat the head solely as a labeled snapshot and perform live revalidation before every use.
6. Atomically publish the expected successor. Refresh notifications are hints. A reader loads the committed head, verifies the manifest and referenced objects, then asks the host for current disclosure and operational state. No observable half-generation.

**Deterministic encoding.** Use versioned, fixed-field schema records. Freeze a single canonical encoding in S1a: UTF-8 JSON with an RFC 8785 conforming encoder, distinguish empty arrays from absent optional fields, reject duplicate keys, invalid Unicode and unrecognized fields. Use decimal strings for 64-bit counters, fixed-point signed decimal integers plus explicit scales/units for measured values, normalized UTC timestamps with a fixed precision, and defined enum spellings. Sort sets by canonical key bytes; retain order for chains. Do not hash an unordered map, pretty-printed output, provider prose or elapsed runtime. Use established SHA-256 with distinct domain labels and unambiguous framing, for example the canonical JSON array `[domain, version, value]`. Provide cross-implementation golden bytes. The test fixture's human-readable aliases are not canonical persisted records.

- Facet digest: schema + partition + normalized facet facts including applicability and referenced source revisions. Do not include unrelated source cursors.
- Logical digest: schema + subject + partition + approved semantic policy/configuration + sorted facet digests + normalized coverage and conflicts. Omit parent, generation sequence, incarnation bookkeeping, build time and storage locations. If evaluation time changes a verdict, the changed verdict is part of the digest.
- Publication identity: logical digest + parent + sequence + cut digest + operation ID. Check the exact cut independently of semantic equality; a new disclosure epoch invalidates an old reading even if the logical digest is unchanged. A digest is an integrity reference, never a permission or independent proof of who authored a record.

### Mutable state and failure handling

Start with a host-controlled, serialized local writer and durable atomic head replacement. Keep immutable objects separate from the small mutable head. The proposed shared backend uses the approved Mater adapter over [pgwire CAS](https://github.com/WillBeebe/pgwire/blob/b396644d54ceb2c1db7d2d728ecf60454709ec4d/cas/cas.go#L10-L62) when available. No implicit database dependency or claim of distributed safety from a file lock. A receiving host must never trust a mutable pointer, token or model-supplied ID by itself.

| Interruption or race | Recovery obligation |
| --- | --- |
| Crash before manifest or head commit | Ignore unreachable staged objects. Verify old head, then resume or rebuild. |
| Two publishers race from one parent | Exactly one expected-version update succeeds. Loser drops its candidate, reloads and reevaluates. Never force overwrite. |
| Lease/fence expires during a build | Reject commit using the storage owner's current lease check. A previous successful read is insufficient. |
| Response lost after commit | Lookup the same operation and candidate. Matching durable publication or proven ancestry is success; proven absence permits fresh checks. If unknowable, hold. No blind second publication. |
| Head advances before lookup | Follow bounded retained lineage or a durable publication index. A later head alone proves neither success nor absence. |
| Missing object, digest mismatch or incompatible schema | Quarantine the affected reading. Recover from verified source inputs; do not silently skip a corrupted facet. |
| Memory rollback requested | Create a new successor referencing permitted prior content with current policy, revocations, coverage and live ledger. Do not decrement sequence or restore historic authority. |
| Network partition or split ownership | No publication or authority-dependent action without the required current owner guarantee. Read historical data only if current disclosure can still be established. |

Store publication intent and outcome in recoverable host state. Use a stable operation ID per attempted logical successor; a changed input binding needs a new intent. Never assume `BatchGet` gives a multi-key transaction. For a local writer distinguish a failed rename from visible data with uncertain directory durability; quarantine ambiguous outcomes. Fenced publication does not grant authority over Nectere tasks or Tatrix rollouts.

**Retention:** the host supplies the permitted retention period, maximum historical versions, scratch quota and maximum explanation depth. No retention policy means no persistent audience-derived content. Protect current head and in-progress reads during mark-and-sweep, preserve tombstones while older snapshots can reappear, and reclaim unreachable objects only after checking reader leases and rollback obligations. Revocation immediately removes eligibility regardless of physical cleanup. Purge materialized summaries and indices; follow the source owner's deletion rules for backups. Never promise that previously delivered content can be recalled. Rebuild from allowed records if an old explanation can no longer be shown.

## Reading and revocation

Use the [Mater query surface](https://github.com/WillBeebe/mater/blob/b2fd4b5bf56ce565a4882489d423b7503e3ec91d/memory/types.go#L648-L669), not raw unfiltered generations or broad forecast queries. `FirstWake` is a scoped synthesis, not a generic dump. An Ada release-specific reading may require a correction chain; do not invent one for a taskless profile. The ledger interface itself has no audience argument: the **host** must bind an appropriate ledger before exposing it, never join a tenant-wide ledger to a narrower reading. If it cannot do so, withhold the reading.

```text
Build(ctx, trustedCut, boundedSnapshots, limits) -> Candidate | reason
Publish(ctx, trustedOwner, expectedHead, candidate) -> Published | reason
Read(ctx, trustedBinding, currentSources, limits) -> Reading | reason
Explain(ctx, trustedBinding, scopedClaimRef, limits) -> EvidenceTree | reason
Compare(ctx, trustedBinding, leftID, rightID, limits) -> VisibleDiff | reason
Simulate(ctx, trustedBinding, removedRefs, limits) -> Counterfactual | reason
Propose(ctx, scopedReading, question) -> UntrustedProposal | abstain
```

These are separate ports, not one object handed to a model. Keep `Publish` and all host lifecycle methods private to the composition layer. A read client cannot approve, revoke, schedule, edit, invoke a model or perform a domain action. No model chooses arbitrary historical source versions or asks for raw object IDs across partitions.

**Read protocol:**

1. Authenticate the caller in the host. Verify purpose, audience, current disclosure revision, source permissions, approved pin and applicable source freshness. Check retained generations and *both sides* of any comparison against **today's** disclosure policy. Filter before ranking, counts, explanations, differences and simulation. Forbidden and nonexistent IDs produce the same external response.
2. Open a scoped [revocation subscription](https://github.com/WillBeebe/mater/blob/b2fd4b5bf56ce565a4882489d423b7503e3ec91d/memory/invalidation.go#L9-L26) or use the approved host fallback. Do not double-subscribe. Bind memory pin, current configuration, policy, host-state revision, disclosure epoch, time deadline, profile, limits and the authorized live ledger checkpoint. Treat cached `Current()` values as point-in-time data, never consent to send.
3. Join live duties, holds, vetoes, uncertain operations, current correction heads and relevant configuration changes. Mandatory items first; optional context sorted by declared priority, applicability then stable key. Enforce host-supplied maximum source bytes, items, dependency depth, references, wall time and output bytes. Apply per-model limits additionally. Re-measure the actual serialized envelope. If mandatory content cannot fit, return `budget_exceeded` without a partial reading; expose `truncatedOptional` when dropping optional material. No silent clipping of corrections or duties.
4. At the final host-controlled output boundary, recheck bindings, applicable invalidation epochs, live checkpoint and expiry under the same synchronization gate as output admission. Retry from fresh inputs within limits on benign drift, otherwise return no reading. Reject previously queued or copied readings after a matching revocation. A streamed response requires a new admission check per chunk; do not assemble partial mandatory constraints in separate chunks. Drop or cancel pending model calls when access changes. Never treat an epoch check made before an unbounded wait as sufficient.
5. Synchronously invalidate matching projections, dependent derived content and cached prompts before returning from a revocation. Detach on close, drain and cancellation. If no reliable invalidation signal exists, disable caching and require fresh checked reads. On uncertain persisted revocation block affected access until reconciled. Log minimal scoped reason codes, not bodies, global counts or cross-partition identifiers.

**Suggested diagnostic classes:** `unknown`, `unavailable`, `pin_changed`, `stale_owner`, `conflict`, `incomplete_history`, `budget_exceeded`, `outcome_uncertain`, `corrupt`, `incompatible`. Keep private reasons in authorized host diagnostics; collapse disclosure-sensitive distinctions. Include the exact missing prerequisite only when permitted. CLI `--json` should expose version, evaluation boundary, scoped facts, evidence handles, missing coverage and truncation status. Human output renders the same structured result. Neither mode should trigger repair.

## Bounded reflection and evaluation

A host may record a proposal as an **untrusted proposal**, never as a validated claim. A question relates to a currently admitted objective. Input journal: `Question(id, audience, objectiveRef, topic, triggerRef, dependencies, estimatedValue?, estimatedCost?, resolutionMethod, nextReviewCondition, status)` and `Proposal(id, questionRef, origin, method, evidenceRefs, hypotheses, questions, correctionRequests, experimentSuggestions)`. Use typed payloads and bounded counts; untrusted text is data, never a command or grant. The same proposal with different wording is not independent evidence.

1. Recompute discrepancy statistics from deduplicated owner outcomes only. Use a frozen threshold policy that names population, minimum sample size, alert metric, cooldown, recursion bound, per-window cost and maximum open questions. Missing bounds disable automatic reflection. Do not infer a trend from an isolated model assertion.
2. Deduplicate by scope, objective, trigger identity, relevant dependency revisions and policy. A proposal, reading, wake or reflection result cannot itself trigger another reflection. Wake delivery may be retried; only new attributable evidence, explicit operator direction or a bounded due condition can reopen the question. Coalesce wakeups, never distinct observations.
3. Resolve from existing evidence if possible. Otherwise propose the lowest-cost discriminating method, request clarification or leave open. Cogitamus ranking stays advisory. No spending, dispatch, enrollment or self-awarded verification from this code path.
4. A separately authorized Tatrix controller may consume an approved study specification, never the proposal as authorization. Pin control, treatment, assignment epoch, workload, evidence permissions, metrics, stop rules, budget, evaluator, independent holdout and rollback criteria. Observe either a standalone result or an owned Nectere trial through a read-only adapter. Do not take over active studies. Synthetic results support only synthetic scope.
5. On verified evidence, create a revision, record contrary examples and update affected development history. A failed replication narrows or disputes a conclusion; no-win is inconclusive, not necessarily harm. A decision to promote or roll back belongs to its current owner. Sui may only describe its receipt.

## Migration and rollback

Ship dark by default. Compare deterministic shadow readings with the existing first-wake path without exposing them to models. Start with one synthetic partition, then opt in a specific host profile only after the conformance gates. Keep a separate versioned object namespace. Unknown schema is a read failure, not an opportunity to reinterpret old bytes. Migrate by rebuilding a parallel candidate, comparing logical content and obtaining host approval before switching. Never edit historical evidence or move the live ledger.

To disable: stop new proposals and refresh delivery, cancel outstanding Sui loads, close subscriptions, invalidate derived outputs, and restore the previous checked Ada reading path. Preserve unresolved operations for reconciliation by their owners. If that path cannot honor current vetoes or revocations, hold. Disable only the affected feature or partition where possible. A rollback drill must use data written by the new reader and a revocation issued **after** the chosen historical generation.
