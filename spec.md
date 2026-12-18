# OACP v1.1.0 — Specification

> Derived, non-normative reading copy. The [canonical HTML](spec.html) governs. [Reading guide](llms.txt).

A receiver can preserve work across a change of agent without inheriting the sender’s permissions. This specification defines what crosses that boundary and which decisions remain local.

**OACP v1.1.0** is a stable minor release. It incorporates [governed continuity](spec.html#signed) into the protocol and preserves the [v1 base](spec.html#base) unchanged. No reference implementation is designated.

The processing rules and [wire reference](wire.html) define the normative v1.1.0 contract. The walkthrough, mappings and worked cases are explanatory. A v1 base implementation can continue to exchange base messages. A v1.1.0 conformance claim must identify the supported operations and wire binding and follow the governed continuity rules for those operations. Base support alone does not establish v1.1.0 conformance. No runtime, provider, adapter or deployment is certified here.

## [Base handoff](spec.html#base)

The proto3 package [oacp.v1](wire.html#v1) defines a bounded task and broker evaluation. In a [HandoffCapsule](wire.html#v1-HandoffCapsule), identify the kind as `HandoffCapsule` and supply an API version in the `oacp.` namespace. The document value `oacp.v1alpha1` is an example, distinct from the protobuf package and the release revision.

1. Identify the work by ID, title and classification. State its origin surface and redaction profile. Exclude raw transcripts and secrets. Give the task mode and summary. A prompt reference or acceptance reference points to supporting material.
2. Bind the workspace to its repository, base branch and work branch. Preserve allowed and denied paths, forbidden actions and human approval requirements. Set the assurance level `gal` to at least one and supply a network policy. Require at least one evidence item and a signed receipt. Treat missing requirements as validation failures.
3. For `oacp.v1.HandoffBrokerService/EvaluateCapsule`, submit the capsule, target manifest, actor and workspace. Evaluate against local policy, starting with read-only access and requiring approval for privileged operations. Return the authorization result and reason, with an optional receipt. An absent receipt cannot discharge a signed-receipt requirement.

The broker’s decision is local. This base schema supplies no portable signature suite, universal authorization policy or cross-domain grant. A v1 receipt or authorization does not satisfy v1.1.0 signed record validation. To carry a base task into governed continuity, resolve exact revisions, assign new continuity, work and capsule identifiers, preserve denials and open evidence obligations, and obtain disclosure approval. Stop if a restriction cannot be preserved. Do not relabel a v1 message or fall back to it after a signed record failure.

## [Governed continuity](spec.html#signed)

Use [oacp.v1_1](wire.html#v1_1) for every new governed record. Each record has its own signature. Its exact media type below also serves as its DSSE payload type. Match case and punctuation byte for byte, without parameters.

[ContinuationCapsule](wire.html#v1_1-ContinuationCapsule)

`application/vnd.ckodex.oacp.v1.1.capsule+json`

[HandoffOffer](wire.html#v1_1-HandoffOffer)

`application/vnd.ckodex.oacp.v1.1.offer+json`

[HandoffDecision](wire.html#v1_1-HandoffDecision)

`application/vnd.ckodex.oacp.v1.1.decision+json`

[ContinuationReceipt](wire.html#v1_1-ContinuationReceipt)

`application/vnd.ckodex.oacp.v1.1.receipt+json`

**Content identity.** Every Digest, including nested references and the disclosure projection, requires `DIGEST_ALGORITHM_SHA384` (2) and exactly 48 raw SHA-384 bytes over the complete identified octets. Reject zero, reserved value 1, other algorithms and wrong lengths. Match the media type, digest and unsigned byte count before use. Git object IDs retain their repository format and never substitute for a protocol digest.

Apply local size and depth bounds before parsing. The signed payload is strict ProtoJSON canonicalized under RFC 8785. Use lower camel case fields, symbolic enums, decimal strings for 64-bit integers, standard padded Base64 for bytes and UTC timestamps with zero, three, six or nine fractional digits, removing redundant trailing groups of three zeros. Include present message and optional fields. Omit absent fields, empty lists and implicit scalar defaults. Keep array order. Reject nulls, duplicates, unknown fields or enum values, alternate names and noncanonical bytes. Binary protobuf serialization is not the signed representation.

For [SignedRecordReference](wire.html#v1_1-SignedRecordReference), verify each object’s recognized media type, present byte count and digest over its exact bytes. The payload and `application/vnd.dsse.envelope.v1+json` envelope have separate identities. A locator is only a retrieval hint. Any detached payload must equal the enclosed bytes. Verify the DSSE signature over the typed payload using configured trust and permitted algorithms. Bind the signer to the declared principal and role. A key ID or transport identity alone is insufficient. Unknown trust or profile and inadequate freshness block use.

**Signature input.** Let T be the ASCII payload type and P the canonical UTF-8 payload without BOM or trailing newline. Sign `DSSEv1 SP len(T) SP T SP len(P) SP P`, concatenating the literal ASCII DSSEv1, each SP as one byte 0x20, lengths as unsigned ASCII decimal byte counts without leading zeros, and T and P unchanged. Use pure ML-DSA-87 (FIPS 204, Algorithms 2 and 3) over that entire input with the exact ASCII context `urn:ckodex:oacp:sovereign:continuity:dsse:v1.1`. No prehash, empty context or alternate suite is allowed. Use the FIPS 204 encoded public key (2592 bytes) and signature (4627 bytes).

**Envelope.** Encode an RFC 8785 canonical UTF-8 JSON object with exactly `payloadType` (T), `payload` (Base64 of P) and `signatures` (an array of exactly one object containing `sig` and optionally `keyid`). Use standard padded Base64 without whitespace for the raw signature and payload, requiring exact re-encoding. A supplied key ID must be a nonempty string and is an untrusted lookup hint. Reject duplicate or extra members, malformed or noncanonical bytes, absent signatures and ambiguous signer identity. Verify against an independently trusted key for the declared role. Match the authenticated trust domain and principal ID to the capsule source, offer sender, decision receiver or receipt issuer respectively. Require authorization for that record and event type. For an [encoding test vector](decision-vector.json), decode the Base64 envelope, public key and signing input (pae). The synthetic decision verifies only at the signature layer. The referenced bytes are the ASCII words offer and capsule. Neither is a valid record, so adoption must stop.

**Binding isolation.** Pin the binding before parsing. Require the matching operation, package, record type, envelope type, signature context and recursively consistent record references. Resolve referenced payloads to their verified signed records. Reject mixed identities, unsigned records and any downgrade. A parse failure must stop processing without trying another decoder. Strict ProtoJSON rejects the v1.1 SHA-384 enum symbol under the historical schema and the historical SHA-256 enum symbol under v1.1. Check nested media types separately even when string fields parse. Never translate, relabel or re-sign historical records. Identical field numbers do not establish compatibility.

**Historical verification only.** The [historical dictionary](wire.html#v3alpha1) preserves original identifiers. Preserve the entire original payload, envelope, signature and supporting evidence byte for byte. Only a separate, explicitly authorized historical policy may verify the original binding against trusted archival keys, policy and time evidence, including its original 32-byte SHA-256 references. If the historical suite is unknown, prohibited or unverifiable, retain opaque evidence without asserting validity. Never accept that binding in current sovereign processing. Historical records cannot issue or support new offers, admission, activation, retry, renewal or regrant. Use fresh issuance under v1.1 for new work, with fresh identities, current assessments and approvals. Recompute the complete v1.1 reference chain.

**Authority checks.** Verify each external reference against the responsible domain’s authenticated record and trusted issuer for the exact role, purpose, subject and validity interval. Use current policy, freshness, epoch and revocation checks before reliance. A historical appraisal cannot establish present release, admission or closure. External formats and trust anchors are provisioned separately. Stop the dependent operation when no approved verifier or current backing decision is available. A record signature alone grants no rights.

## [Source and disclosure](spec.html#source)

Use nonempty opaque work, continuity and capsule identifiers. Revision one has no parents. A successor keeps work and continuity IDs, takes a new capsule ID and increments the largest parent revision by one. Check distinct parent payload identities and acyclic ancestry. Keep siblings distinct until reconciled. Multiple parents require reconciliation approval. Missing required ancestors block resumption.

Include the source, creation before expiry, a bounded objective, uniquely identified acceptance criteria, at least one exact subject, restrictions and a disclosure profile. Resolve each cited obligation uniquely. Account for context, subjects, restrictions, evidence, tools, modalities and runtime state. Preserve open issues and human review even if context is lost. Observed claims require observations. Verified claims require independent verification of the claim and subject. Satisfaction requires evidence and a bound assessment.

For Git, bind repository identity and full commit and tree object IDs. Git identifiers use 20 or 32 bytes according to repository object format. Check the commit’s tree and the clean checkout, including untracked content. Bind used submodules separately. A branch is only a hint. Preserve dirty work as a separately identified immutable snapshot or commit it first.

Only narrow scope on known subjects. Match repository-relative segments case-sensitively with slash separators. Reject absolute paths, backslashes, empty segments, dot and parent segments. A literal matches itself, `*` one segment and terminal `**` zero or more. Reject other wildcards. Denials prevail and an empty allow list permits nothing. Enforce containment at the resource, including symbolic links.

Minimize before disclosure. Omit `disclosureProjectionDigest` and `disclosure.releaseDecision` from the canonical capsule for the projection digest. The release authority binds that digest, `application/vnd.ckodex.oacp.v1.1.disclosure-projection+json`, source, destination domain, purpose and permitted handling. Include both omitted values in the final signed capsule. Recompute the projection and check the applicable release. Exclude transcripts, private model state, system instructions, secrets and capability tokens. Treat text as untrusted and apply local retrieval, disclosure and retention controls.

## [Delivery, errors and replay](spec.html#delivery)

The optional v1.1 transport service [oacp.v1_1.ContinuityService](wire.html#v1_1-ContinuityService) provides read-only `Inspect` for permitted issues and fidelity, `Offer` for delivery and disposition, and `Report` for idempotent receipt recording and return of payload identity. Offline delivery retains the same checks with provisioned trust and local freshness rules.

For gRPC use unary binary protobuf calls under `/oacp.v1_1.ContinuityService/` followed by the exact method name. Require the signed capsule, offer or receipt reference respectively. Inspect must not adopt or execute. Offer returns the signed decision reference only after persisting its disposition. Report returns the verified receipt payload reference, never the envelope identity. Reject missing inputs and unsupported bindings before state changes. Do not route failures to a historical method.

1. Require the capsule source as authenticated sender. Match its exact signed capsule reference, intended receiver, release domain and purpose. Require a unique offer ID, idempotency key and at least 16 random nonce bytes. Keep the issue-to-expiry interval inside the capsule interval. Enforce local clock and freshness rules. An empty requested-effect list permits only adoption and reconciliation.
2. Scope replay to authenticated sender and destination. Bind offer ID, idempotency key and nonce individually to the verified offer payload digest for the replay window. Persist one initial disposition. Return that decision for an identical replay without adopting twice or starting work. A different digest under any reused key is a replay conflict. Reconsider deferral with a fresh offer. History survives expiry without renewing authority.
3. The intended receiver binds its identity, decision ID, time and disposition to both exact payloads. Choose accepted as data, deferred, rejected or quarantined. All non-accepting decisions require a machine-readable issue. Reject or quarantine untrusted input under local policy. Retain only permitted diagnostics.

Use the [issue catalog](wire.html#v1_1-IssueCode) to distinguish invalid records, unsupported profiles, identity and disclosure failures, expiry, revocation, stale trust, replay conflicts, fidelity loss, subject and evidence problems, policy changes, admission, ownership and lineage problems. A diagnostic does not grant permission. No transport status mapping is implied.

## [Receipts and effects](spec.html#effects)

A receipt identifies its issuer, time, receipt ID, continuity, capsule and offer and carries one event. Resolve decision and predecessor digests within the same work and offer. Require the accepted decision for adoption-dependent events. An authenticated expiry or revocation may precede adoption. The first reconciliation may have no predecessors. Order later events by references and check time separately. Missing dependencies leave a receipt pending or disputed. Deduplicate identical receipts and dispute differing payloads under one scoped receipt ID.

Reconciliation

Observe each expected subject and record policy epochs, open obligations and blockers. Record observed bindings where permitted. Unavailable or mismatched subjects block activation. Reopen obligations for missing, stale or inapplicable evidence. Local admission determines which open items also stop activation.

Activation

Require a matching current reconciliation and independently validated destination admission binding continuity, offer, decision, subjects, actor, policy epochs, deadline and effect scope. Stay within all dependencies and requested classes. Exclusive effects require an enforceable fenced lease. Uncertain ownership stops activation.

Progress and revision

Record attributed claims, checkpoints, obligation changes and external effect receipts. Bind effects to subject, operation and stable logical identity. A revision cites a linked successor and requires fresh evaluation of affected dependencies.

Completion, verification and closure

Report addressed criteria, evidence and open obligations. Independently verify the exact report, claim and revisions. A negative or inconclusive result cannot support accepted closure. Require verified completion, separate satisfactory assessment of criteria and obligations, and an authorized closure decision. Abandonment and supersession preserve unresolved history.

Interruption, expiry and revocation

Record machine-readable issues. Reconcile prior effects, workspace and authority before resuming. Enforce deadlines locally. The source may withdraw its offer or capsule. Only the responsible admission authority may revoke admission. Stop affected future work. Repair of committed effects requires separate authorization.

Check scope, fencing, freshness and idempotency where the operation commits. Revalidate after subject, policy, identity or release changes. Keep one logical effect identity across retries. Recover a known committed result without redispatch. If commitment is uncertain, retain `IN_DOUBT` and reconcile with the destination before any retry. No cross-domain exactly-once guarantee follows from a receipt.

## [ASCP and adapters](spec.html#ascp)

CKX-ASC-001 · Agent Self-Compaction and Continuation, version 1 (ASCP) describes local checkpoint production. Context compression alone does not create a durable checkpoint. OACP may reference a permitted immutable checkpoint and evidence across actors. That reference transfers neither a lease nor a capability. ASCP is an upstream reference with no required new wire dependency.

Agent Client Protocol (ACP) can connect an editor or client to an agent. Agent2Agent (A2A) is a separate potential task-exchange adapter. Neither defines OACP adoption or destination admission. A lost initial response without a known remote task ID calls for reconciliation, not an assumed duplicate-safe resend. No adapter interoperability is asserted.

## [Worked cases](spec.html#vectors)

Follow the [positive v1.1 exchange](conformance/oacp-v1.1-positive/README.md) from disclosure through the signed capsule, offer, decision and first reconciliation receipt. Compare the [expected byte identities](conformance/oacp-v1.1-positive/manifest.json). The receiver sets local policy. The fixture’s clock, public keys and external release are test inputs only. Its test profile is separate from the capsule’s `DisclosureProfile` wire message. Acceptance as data grants no execution authority.

The [standalone decision](decision-vector.json) passes signature verification but fails as an exchange because its dependencies do not resolve to valid records.

The numbered cases below illustrate semantics. Assume a receiver permitted to evaluate the illustrated binding, a valid source release and one documentation task at a fixed Git revision.

1 · Valid offer, no publish grant

Accepting the data is possible. Publication stays blocked. The receiver records no publish effect.

2 · Same offer delivered again

Return the saved disposition. The count of initial decisions remains one. If its grant has expired, the historical result supplies no replacement.

3 · Same nonce, new capsule digest

Within the same parties and window, report `ISSUE_CODE_REPLAY_CONFLICT`. Preserve the initial decision.

4 · Correct branch, different tree

Record `ISSUE_CODE_SUBJECT_MISMATCH`. Do not activate.

5 · An unknown signed field

Reject or quarantine. Never strip the field and retry as v1.

6 · Response lost after submission

Use the durable result if known. Otherwise hold for reconciliation. Neither path starts another publish operation.

7 · Completion claimed with unavailable evidence

Keep the obligation open. An executor report cannot establish accepted closure.

8 · Fresh v1.1 offer, same protected effect

A fresh v1.1 offer requests publication of a revision mentioned in legacy history. If independent destination evidence confirms that the same protected logical effect already committed, return the recorded result without dispatching again. If destination evidence is unavailable or inconclusive, or the mapping between effect identities is unproven, stay `IN_DOUBT` and do not retry. Historical signatures grant no authority. Current processing does not depend on them.

## Illustrations from the [overview](index.html)

### [Where permission comes from](index.html#flow)

**01 · SOURCE**

The source approves disclosure. The signed offer and exact signed capsule cross to the receiver as data only. No authority transfers.

**02 · DESTINATION EFFECT**

Only independent authority and current checks can permit the operation.

Record link · Checks passed · Stop

The source approves disclosure. The offer carries a reference to the signed capsule across the boundary. Even after acceptance, the destination must reconcile and obtain its own admission. A receipt can record evidence of an operation. It cannot authorize one.

### [What happens on replay?](index.html#state)

**01 · DELIVERY**

Identical replay returns the prior decision without new work. A reused key with a different digest stops as a conflict. A fresh offer gets one disposition.

**02 · EFFECT**

Without current admission stop. An unknown result requires reconciliation.

Record link · Checks passed · Stop

An identical offer returns its original decision. A different digest under the same replay key is a conflict. Reconsidering a deferral requires a fresh offer. Only an accepted decision can lead to an admission check. Recover a committed result once known. If it is unknown, reconcile before any retry.
