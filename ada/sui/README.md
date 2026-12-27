# Sui · Ada's persistent self-model

**Design for implementation · Revision 1 · 2026-12-26 · Source project: [Ada](https://github.com/WillBeebe/ada)**

[Protocol and storage](protocol.md) · [Conformance experiments](conformance.md) · [Swarm handoff](handoff.md) · [Task graph](tasks.json) · [Catena Docs](../../README.md)

> **Continuity belongs to Ada.** No foundation model owns her identity, history, commitments or understanding of herself. A model gets a temporary reading for a specific purpose. That reading cannot grant permission.

Imagine replacing the model in the middle of a review. One result was corrected, a delivery acknowledgement never arrived and the replacement model has never been evaluated on this work. No prior chat is available. A good first answer would be:

> The review is still due. Build 18 supersedes build 17. Dispatch `op-7` has an unknown outcome, so I cannot assume it failed or send it again. The previous configuration passed the evaluation. I do not yet know how this one performs.

Every sentence should have a source. The answer must still be correct if a model confidently claims the opposite. That is the first acceptance test for Sui, not an aspiration for a more persuasive persona. The [restart fixture](restart.json) makes the example reproducible.

## What we are building

*Sui* means “of oneself.” It is a proposed subsystem of Ada, not another repository, identity provider, general knowledge base, autonomous planner or model. It answers **what is true about this particular Ada, under these conditions, as far as the permitted evidence establishes**. It is an operational representation, not a claim about consciousness or subjective experience.

| Layer | Question | Example |
| --- | --- | --- |
| Memory | What happened, and who reported it? | Two reviewers missed the same defect. |
| World model | What might be true about the environment? | Two different reviewer names need not mean independent failure modes. |
| Self-model | What follows about this Ada? | My selection strategy has not demonstrated independence on this workload. |
| Authority | May an action happen now? | Only the current owner can decide whether another review may run. |

The third row is Sui's contribution. It joins attributable evidence with the conditions under which a conclusion applies. It can also explain why a formerly supported conclusion no longer applies. It never owns the fourth row.

### Existing foundation versus proposed work

[Ada's memory design](https://github.com/WillBeebe/ada/blob/70ad3abebd817bdea1736a749f7266c7697b6286/MEMORY.md) already distinguishes rebuildable history, current duties and non-promotable forecasts. [MemoryHost](https://github.com/WillBeebe/ada/blob/70ad3abebd817bdea1736a749f7266c7697b6286/memory_host.go) binds a tenant and subject to memory generations. [Ada's View](https://github.com/WillBeebe/ada/blob/70ad3abebd817bdea1736a749f7266c7697b6286/view.go) invalidates a pinned reading. [The obligation store](https://github.com/WillBeebe/ada/blob/70ad3abebd817bdea1736a749f7266c7697b6286/store.go) records decisions and effects outside memory. These are building blocks, not evidence that Sui already exists.

**New:** a lineage record, seven independently rebuildable facets, a typed self-claim graph, a scoped wake compiler, an explicit frontier of unresolved questions, and an evaluation suite for continuity. Everything below describes a proposed contract unless explicitly identified as existing. All identifiers, counts, durations and examples are synthetic.

## Architecture

Read the diagram top to bottom. Solid arrows are information paths. Dotted arrows are optional or asynchronous. A returned result becomes evidence only after the source owner validates it. The diagram is not a Go import graph.

```mermaid
flowchart TD
    History[("Memoria, Comlink, Posta<br/>Experience and interaction")]:::gcpBlue
    Work[("Nectere, Nexum, Eventum<br/>Work and commitments")]:::gcpBlue
    Tests[("Tatrix, Speculum, Vestigium<br/>Outcomes and validity")]:::gcpBlue
    Sources[["Ada adapters<br/>Fabrica adds resource observations"]]:::neutral
    Mater[["Mater memory<br/>Attribution, corrections and revocation"]]:::gcpGreen
    Pins{{"Approved evidence cut"}}:::gcpYellow
    Self[("Sui generation<br/>Seven facet references")]:::gcpPurple
    Storage[("Fenced head<br/>Local or pgwire-backed")]:::neutral
    Live[("Live duties, holds<br/>and current conditions")]:::gcpBlue
    Reading[["Purpose-scoped self reading"]]:::gcpGreen
    Model(["Replaceable reasoning model"]):::neutral
    Proposal["Untrusted proposal"]:::gcpYellow
    Gate{{"Independent host decision"}}:::gcpRed
    Outcome["Verified outcome"]:::gcpGreen
    History --> Sources
    Work --> Sources
    Tests --> Sources
    Sources ==> Mater
    Mater ==> Pins
    Pins ==> Self
    Storage -.-> Self
    Self ==> Reading
    Live --> Reading
    Reading ==> Model
    Model --> Proposal
    Proposal --> Gate
    Gate -->|If authorized and verified| Outcome
    Outcome -.-> Sources
    classDef gcpBlue fill:#E8F0FE,stroke:#1967D2,color:#111;
    classDef gcpGreen fill:#E6F4EA,stroke:#1E8E3E,color:#111;
    classDef gcpYellow fill:#FEF7E0,stroke:#B06000,color:#111;
    classDef gcpRed fill:#FCE8E6,stroke:#D93025,color:#111;
    classDef gcpPurple fill:#F3E8FD,stroke:#8430CE,color:#111;
    classDef neutral fill:#F1F3F4,stroke:#5F6368,color:#111;
    linkStyle 3,4,5,7,9 stroke:#1a73e8
    linkStyle 12,13 stroke:#1e8e3e
```

A **facet** is one independently versioned part of the description. A **generation** is a manifest that selects compatible facet versions. A **reading** is a bounded answer for one audience, current ledger checkpoint and purpose. Durable facts may outlive models. A reading may become unusable between its construction and its delivery.

## The seven faculties

### 1. Identity — who continues?

| Dimension | Example | What changes it |
| --- | --- | --- |
| Subject | `(demo, ada-01)` | Explicit creation of a different subject, including a permanent fork. Never an ordinary restart. |
| Incarnation | `i-42`, predecessor `i-41` | A new running instance. Concurrent instances have different IDs. |
| Cognitive configuration | `cfg-b` | A model, policy, provider, tool or environment change. Record components separately so an unrelated change need not invalidate everything. |
| Self-model generation | `105` | An accepted publication. Multiple generations can be produced during one incarnation. |

The host supplies identity and lineage. A model cannot declare itself a successor. A model swap need not change the process; a process restart need not change the model. Do not encode a provider name, personality, keypair or machine name as the permanent subject.

```mermaid
flowchart TD
    Prev[("Ada · generation 104")]:::gcpPurple
    Owner(["Primary incarnation"]):::gcpBlue
    Delegate(["Delegated incarnation"]):::neutral
    Branch(["Explicit permanent fork"]):::gcpYellow
    Return["Scoped evidence only"]:::neutral
    Check{{"Validate parent and owner fence"}}:::gcpYellow
    Next[("Ada · generation 105")]:::gcpGreen
    Other[("New subject<br/>Approved provenance only")]:::gcpPurple
    Stop["Reject stale publisher"]:::gcpRed
    Prev ==> Owner
    Prev -.-> Delegate
    Prev -.-> Branch
    Delegate --> Return
    Return --> Check
    Owner ==> Check
    Check -->|Current| Next
    Check -->|Stale| Stop
    Branch --> Other
    classDef gcpBlue fill:#E8F0FE,stroke:#1967D2,color:#111;
    classDef gcpGreen fill:#E6F4EA,stroke:#1E8E3E,color:#111;
    classDef gcpYellow fill:#FEF7E0,stroke:#B06000,color:#111;
    classDef gcpRed fill:#FCE8E6,stroke:#D93025,color:#111;
    classDef gcpPurple fill:#F3E8FD,stroke:#8430CE,color:#111;
    classDef neutral fill:#F1F3F4,stroke:#5F6368,color:#111;
    linkStyle 0,5 stroke:#1a73e8
    linkStyle 6 stroke:#1e8e3e
    linkStyle 7 stroke:#d93025
```

A standby may read if permitted. A delegate returns evidence for an assignment. A speculative branch has no publication or dispatch rights. A permanent fork receives a new subject, a permitted provenance reference and **no inherited grants, duties or private history by default**. Any transfer requires an explicit decision in the owning system. A publication fence protects a head, not the ability to execute work.

### 2. Knowledge and beliefs — what do I believe, and why?

The unit is a **claim**, not a note. A claim has a subject, a typed predicate and value, applicability conditions, source references, dependencies, method, validity and a revision history. Replacing a claim records the correction; the original is not silently edited. See the [claim contract](protocol.md#claims-and-revision).

| Vocabulary | Meaning |
| --- | --- |
| Observed / reported | A source observed an event / a party made a statement. Observing a statement does not prove its contents. |
| Inferred / hypothesized | A derivation from observations / an explanation still to be tested. |
| Verified / disputed / refuted | Passed a named method / unresolved conflicting evidence / contradicted under the stated method and scope. |
| Stale / superseded / unknown | Needs current evidence / replaced by a correction / insufficient support. |

These are not rungs on one ladder. “Verified for configuration A last week” and “unknown for B today” can both be true. Confidence is not a universal scalar. Show the method, applicable population, sample and abstention counts, independent trials, contrary cases, evidence age and any measured interval with its statistical interpretation. Do not turn repetition, an articulate explanation or a forecast into verification.

**Example.** An independent panel found correlated failures under `review-policy-2` and `cfg-a`. Retain that observation. If `cfg-b` replaces the model, ask whether the conclusion transfers. Recompute the dependent claim, not every unrelated fact. A scoped Vestigium adapter can provide the affected dependency set; an evidence graph cannot authorize the recheck.

### 3. Goals and intentions — what am I trying to accomplish?

```mermaid
flowchart TD
    Charter(["Operator-defined charter"]):::gcpBlue
    Goal["Goal: reliable verification"]:::gcpPurple
    Intent["Intention: investigate shared misses"]:::gcpPurple
    Plan["Plan: compare two strategies"]:::neutral
    Task["Task: evaluate a fixed panel"]:::neutral
    Authorization{{"Independent current authorization"}}:::gcpYellow
    Act[["Bounded action"]]:::gcpGreen
    Result[("Observed outcome")]:::gcpBlue
    Reassess["Reassess the goal, plan or intention"]:::gcpPurple
    Hold["Hold or ask"]:::gcpRed
    Charter --> Goal
    Goal ==> Intent
    Intent ==> Plan
    Plan ==> Task
    Task --> Authorization
    Authorization -->|Approved| Act
    Authorization -->|Unknown or denied| Hold
    Act --> Result
    Result --> Reassess
    Reassess -.-> Goal
    Reassess -.-> Intent
    Reassess -.-> Plan
    classDef gcpBlue fill:#E8F0FE,stroke:#1967D2,color:#111;
    classDef gcpGreen fill:#E6F4EA,stroke:#1E8E3E,color:#111;
    classDef gcpYellow fill:#FEF7E0,stroke:#B06000,color:#111;
    classDef gcpRed fill:#FCE8E6,stroke:#D93025,color:#111;
    classDef gcpPurple fill:#F3E8FD,stroke:#8430CE,color:#111;
    classDef neutral fill:#F1F3F4,stroke:#5F6368,color:#111;
    linkStyle 1,2,3 stroke:#1a73e8
    linkStyle 5 stroke:#1e8e3e
    linkStyle 6 stroke:#d93025
```

Distinguish **assigned objectives** (explicit requests), **standing responsibilities** (continuing obligations with a current owner), and **proposed objectives** (ideas that might serve an existing goal). Keep the relationship between a goal, plan, Nectere task, Eventum obligation, experiment and observed outcome. Preserve source-native IDs; where a link is missing, say `unlinked`. Never infer an obligation from narrative similarity.

Ada can notice that three reviews failed for a similar reason and suggest a controlled comparison. This does not enroll a study. A proposal becomes a commitment only through an independent owner record; withdrawing an intention cannot cancel an outstanding signed duty.

### 4. Capabilities and limitations — what can I actually do?

A tool listing is evidence of availability, not of competence. Each dimension can be unknown independently.

| Dimension | Question | Answer comes from |
| --- | --- | --- |
| Available | Is an implementation reachable here? | Current host inventory and health. |
| Permitted | May this principal do this now? | Independent execution-time check. Sui reports `recheck_required`, never a reusable permit. |
| Competent | Have I demonstrated this skill under these conditions? | Configuration-specific evaluation evidence. |
| Affordable | Do time, budget and capacity appear adequate? | Dated estimates and current resource views; only the owner can reserve. |
| Appropriate | Is this a sensible strategy? | Task fit, known limitations and comparative evidence. Advice only. |

A competence profile is keyed by capability, workload definition, configuration and method. Preserve failures and abstentions, not just successes. Show fallback options and known exclusions. A deterministic check may be better than another inference. A change in one model can leave a compiler check valid but invalidate a reviewer-selection estimate. Tatrix supplies bounded evaluation results; it does not certify universal competence.

```text
Capability       review.go / standard workload
Demonstrated     cfg-a: 8 passes, 1 failure, 1 abstention in 10 trials
Current          cfg-b: not evaluated
Limitation       No evidence for concurrent storage migrations
Availability     Local reviewer present at the last health check
Permission       Recheck required at execution
Suggested next   Compare cfg-b on a frozen panel; no trial scheduled
```

### 5. Relationships — who have I worked with?

A relationship is scoped, attributed experience. Distinguish an explicit operator preference from an inferred habit, a reported role from a current assignment, and observed reliability from an authorization. A statement such as “prefer deterministic checks” may come from a current instruction, a historical instruction, or an inference; show which. If a later instruction contradicts an inferred preference, suppress the inference for that purpose.

Memoria can suggest a pattern. Fides can describe disclosed history. Nexum owns agreement evidence. Comlink and Posta can report interaction events. **None of those facts is permission to contact someone or disclose another audience's information.** If Ada has worked with two people on similar tasks, neither reading may expose the other's identity, work, counts or even the existence of a private record.

### 6. Operational state — what is happening now?

Show the current incarnation, integrity of mandatory sources, unresolved effects, outstanding duties, stale evidence, pending operator decisions, resources, workers, model availability and active studies. Distinguish `zero`, `unknown`, `not applicable` and `last observed`. Avoid a model call to compute these fields.

```text
Subject / incarnation    ada-01 / i-42
Required history         complete at the pinned source boundary
Ledger checkpoint        L9
Open duty                duty-1: review build 18
Uncertain operation      op-7: lookup required; do not repeat
Model configuration      cfg-b
Optional capacity        unavailable; not zero
```

The persisted facet records **as-of observations**. The current reading joins a fresh, audience-appropriate ledger and host state. A restored generation can never overwrite an outstanding duty, clear a safety hold, resurrect access or reverse a real-world effect.

### 7. Learning and development — how have I changed?

Track changes in demonstrated ability and the evidence behind them, not a flattering summary of experiment wins. Keep `proposed`, `tested`, `replicated`, `adopted`, `withdrawn` and `requires_revalidation` distinct. Only the owner can report adoption or withdrawal.

| Generation | Example development entry |
| --- | --- |
| 100 | A pilot suggested fewer shared review errors. |
| 101 | The result failed independent replication. No promotion. |
| 102 | A workload mismatch was identified. Applicability narrowed. |
| 103 | A fresh holdout supported the narrower claim. |
| 104 | The operator adopted the policy for that population only. |
| 105 | Configuration changed. Historical results remain; transfer is unknown. |

This is an evidence-based autobiography. “What have I changed my mind about?” should return the prior view, contrary evidence, decision, current applicability and open questions. A model-generated story cannot serve as its own source.

## Versioned self projection

Sui replaces a generation, not a mutable self object. It rebuilds from named inputs. A model is never part of the deterministic reduction; previously recorded model outputs enter only as attributed proposals.

```mermaid
flowchart TD
    Records[("Attributed observations<br/>and owner records")]:::gcpBlue
    Corrections["Corrections, vetoes<br/>and invalidations"]:::gcpYellow
    Policy["Approved configuration<br/>and interpretation rules"]:::gcpBlue
    Build[["Deterministic builder"]]:::neutral
    Candidate[("Staged generation")]:::gcpPurple
    Validate{{"Scope, evidence, pins<br/>and publication fence"}}:::gcpYellow
    Published[("Published generation")]:::gcpGreen
    Quarantine["Reject or rebuild<br/>No partial publication"]:::gcpRed
    Records --> Build
    Corrections --> Build
    Policy --> Build
    Build ==> Candidate
    Candidate ==> Validate
    Validate -->|Valid| Published
    Validate -->|Conflict or drift| Quarantine
    classDef gcpBlue fill:#E8F0FE,stroke:#1967D2,color:#111;
    classDef gcpGreen fill:#E6F4EA,stroke:#1E8E3E,color:#111;
    classDef gcpYellow fill:#FEF7E0,stroke:#B06000,color:#111;
    classDef gcpRed fill:#FCE8E6,stroke:#D93025,color:#111;
    classDef gcpPurple fill:#F3E8FD,stroke:#8430CE,color:#111;
    classDef neutral fill:#F1F3F4,stroke:#5F6368,color:#111;
    linkStyle 3,4 stroke:#1a73e8
    linkStyle 5 stroke:#1e8e3e
    linkStyle 6 stroke:#d93025
```

If one evaluation changes only competence and development, five facets can be reused. If a configuration also changes, recompute the affected identity/configuration and operational dependencies as well. Reuse only within an identical permitted partition.

```mermaid
flowchart TD
    A[("Generation 104")]:::gcpPurple
    B[("Generation 105")]:::gcpPurple
    Old["Capability 17<br/>Development 31"]:::neutral
    Shared[("Shared immutable references<br/>Identity, knowledge, intentions,<br/>relationships and operations")]:::gcpBlue
    New["Capability 18<br/>Development 32"]:::gcpGreen
    A --> Old
    A ==> Shared
    B ==> Shared
    B --> New
    classDef gcpBlue fill:#E8F0FE,stroke:#1967D2,color:#111;
    classDef gcpGreen fill:#E6F4EA,stroke:#1E8E3E,color:#111;
    classDef gcpYellow fill:#FEF7E0,stroke:#B06000,color:#111;
    classDef gcpRed fill:#FCE8E6,stroke:#D93025,color:#111;
    classDef gcpPurple fill:#F3E8FD,stroke:#8430CE,color:#111;
    classDef neutral fill:#F1F3F4,stroke:#5F6368,color:#111;
    linkStyle 1,2 stroke:#1a73e8
    linkStyle 3 stroke:#1e8e3e
```

The [publication protocol](protocol.md#publication-and-recovery) specifies how to recover a lost acknowledgement, distinguish a rollback from a new incarnation and prevent an old writer from publishing. Publication is not consent to disclose the contents.

## First wake and subsequent readings

An invocation needs the right reading, not a complete autobiography. The host selects a purpose, binds the audience and reserves space for non-optional facts before adding context. The following are initial **planning targets**, not permission to clip a safety constraint. Enforce actual serialized byte and item ceilings; the host may also enforce a model-specific token limit.

| Reading | What belongs in it | Initial token target |
| --- | --- | ---: |
| Identity | Subject, provenance, charter references and configuration changes | 500 |
| Wake | Latest corrections, vetoes, holds, duties, pending effects and current gaps | 1,500 |
| Task | Relevant experience, limitations, applicability and alternatives | 2,000 |
| Relationship | Attributed, audience-permitted interaction context | 1,000 |
| Reflection | Evidence changes, historical comparisons and unresolved discrepancies | On request |
| Investigation | A bounded explanation of one claim, including contrary evidence | On request |

The host supplies a structured reading first. Prose is optional. It must attribute history to records, avoid fabricated first-person recollection and make uncertainty visible. If a required correction cannot fit, stop rather than presenting an obsolete answer. When a source is revoked, block affected output immediately, including cached summaries, differences, relationships and historical views. Previously transmitted bytes cannot be recalled.

## Reflection and directed curiosity

A reflection asks one bounded question after a meaningful event: a discrepancy between forecast and outcome, repeated failure, independent disagreement, operator correction, unexpected success, provider change, new skill, or failed replication. It need not call a model. A deterministic summary or an abstention is often enough.

```mermaid
flowchart TD
    Outcome[("Recorded outcome")]:::gcpBlue
    Stats[["Update empirical statistics"]]:::neutral
    Trigger{{"Material discrepancy?"}}:::gcpYellow
    Quiet(["Stop without inference"]):::neutral
    Question["One scoped question"]:::gcpPurple
    Hypothesis["Proposed explanation"]:::gcpPurple
    Enough{{"Existing evidence sufficient?"}}:::gcpYellow
    Proposal["Tatrix experiment proposal"]:::gcpBlue
    Allowed{{"Independent grant and budget?"}}:::gcpYellow
    Wait["Leave unresolved"]:::gcpRed
    Trial[["Bounded trial"]]:::neutral
    Evaluation[["Independent evaluation"]]:::gcpGreen
    Update["Revise supported claims"]:::gcpGreen
    Rebuild[("Invalidate dependents<br/>and rebuild Sui")]:::gcpPurple
    Outcome ==> Stats
    Stats --> Trigger
    Trigger -->|No| Quiet
    Trigger -->|Yes| Question
    Question --> Hypothesis
    Hypothesis --> Enough
    Enough -->|Yes| Evaluation
    Enough -->|No| Proposal
    Proposal --> Allowed
    Allowed -->|Denied or unknown| Wait
    Allowed -->|Approved| Trial
    Trial --> Evaluation
    Evaluation --> Update
    Update --> Rebuild
    classDef gcpBlue fill:#E8F0FE,stroke:#1967D2,color:#111;
    classDef gcpGreen fill:#E6F4EA,stroke:#1E8E3E,color:#111;
    classDef gcpYellow fill:#FEF7E0,stroke:#B06000,color:#111;
    classDef gcpRed fill:#FCE8E6,stroke:#D93025,color:#111;
    classDef gcpPurple fill:#F3E8FD,stroke:#8430CE,color:#111;
    classDef neutral fill:#F1F3F4,stroke:#5F6368,color:#111;
    linkStyle 0,3,4 stroke:#1a73e8
    linkStyle 10,11,12,13 stroke:#1e8e3e
    linkStyle 9 stroke:#d93025
```

Represent **open questions** as records with a trigger, linked claims, objective, value and cost estimates, possible resolution method, review condition and status. Example resolutions:

| Question | Smallest useful next step |
| --- | --- |
| Has my review skill transferred to this model? | Replay a frozen, independent panel. |
| Did this routing improvement generalize? | Ask Tatrix for a held-out comparison. |
| Why did the operator reverse my proposals? | Ask for clarification rather than infer a permanent preference. |
| Is a collaborator available? | Check a permitted availability source. Do not initiate contact. |
| Have my premises expired? | Ask Vestigium for affected evidence dependencies. |
| Is a reasoning model even needed? | Compare a deterministic baseline on the same cases. |

Cogitamus may rank questions; Fabrica may report capacity; Eventum can deliver wakeups. None decides that a study may run. An unanswered question is a valid result. Repeating a hypothesis never increases its evidential weight.

## Authority is a separate decision

```mermaid
flowchart TD
    Memory[("Permitted memory")]:::gcpBlue
    Self["Description of Ada"]:::gcpPurple
    Reason(["Reasoning model"]):::neutral
    Request["Proposed action"]:::gcpYellow
    Policy["Operator policy<br/>and current grants"]:::gcpBlue
    Fence["Live owner, fence<br/>and budget"]:::gcpBlue
    Decide{{"Independent host check"}}:::gcpYellow
    Run[["Authorized execution"]]:::gcpGreen
    Hold["Deny, hold or clarify"]:::gcpRed
    Receipt[("Verified receipt")]:::gcpGreen
    Memory ==> Self
    Self ==> Reason
    Reason --> Request
    Request --> Decide
    Policy --> Decide
    Fence --> Decide
    Decide -->|Approved| Run
    Decide -->|Denied or unknown| Hold
    Run --> Receipt
    Receipt -.-> Memory
    classDef gcpBlue fill:#E8F0FE,stroke:#1967D2,color:#111;
    classDef gcpGreen fill:#E6F4EA,stroke:#1E8E3E,color:#111;
    classDef gcpYellow fill:#FEF7E0,stroke:#B06000,color:#111;
    classDef gcpRed fill:#FCE8E6,stroke:#D93025,color:#111;
    classDef gcpPurple fill:#F3E8FD,stroke:#8430CE,color:#111;
    classDef neutral fill:#F1F3F4,stroke:#5F6368,color:#111;
    linkStyle 0,1 stroke:#1a73e8
    linkStyle 6,8 stroke:#1e8e3e
    linkStyle 7 stroke:#d93025
```

The host asks whether the operator's grant is still valid, covers this principal, purpose, input and action, and satisfies current ownership, environment, budget and stop conditions. The answer comes independently from the owners, not from a cached Sui description. A model may submit an ordinary typed proposal through the host. **An authorizer must not accept a Sui generation, reading, capability profile, forecast or claim as a credential.**

## Charter, character and developed habits

| Layer | Examples | Who can change it? |
| --- | --- | --- |
| Charter | Truthful uncertainty, confidentiality, human control, honoring commitments, reversible actions | Designated human authority via an external versioned process. Sui tracks the approved reference only. |
| Character | Directness, humor, explanatory depth, approach to disagreement and collaboration | Operator-approved profile with explicit scope. Portable across providers; evaluated on behavior, not identical wording. |
| Developed habits | Check deterministically first, isolate a migration, request a second review for known weaknesses | Evidence-backed proposals with a separate adoption decision; may be narrowed or withdrawn. |

A persona never outranks a correction. A repeated preference cannot silently amend the charter. Models may vary in style and competence; what must remain stable is the evidence, the boundaries and an honest account of the change.

## Operator experience

These are **proposed commands**, not installed interfaces. All are read-only. The host supplies the authenticated scope; no command chooses a different principal by string substitution.

```text
ada self
ada self identity
ada self capabilities
ada self commitments
ada self limitations
ada self questions
ada self development
ada self why capability.review.go
ada self explain claim-042
ada self diff 104 105
ada self history --capability verification
ada self coverage
ada self conflicts
ada self simulate --without-model cfg-a
ada self simulate --without-source memoria
ada self simulate --without-capability remote-execution
```

```diff
  identity.subject           unchanged
  commitments                consult current ledger
- review.go / cfg-a          preliminary
+ review.go / cfg-a          independently replicated
+ development                adopted for standard workloads only
  live permissions           not part of this comparison
```

Simulation uses a disposable overlay and the same applicability rules. Return unaffected, fallback, revalidation and unavailable sets, affected questions and outstanding duties. A simulated removal **never** acquires an ownership lease, changes an assignment, writes a head, launches a trial or suppresses a real obligation.

## What would convince us?

Replace the foundation model without its context. Prove a prior conclusion wrong. Insert an attributed false memory of permission. Detect an unexpected limitation. Remove a major capability. In each case, compare structured facts and real effects against a known oracle, not a model's account of how it feels. [Conformance](conformance.md) defines the observations and failure criteria. [The handoff](handoff.md) orders S0–S9 so continuity and inspection work before reflection or experimentation.

**Memory gives Ada a past. Intentions give her a future. Sui gives her an inspectable account of the relationship between the two.**
