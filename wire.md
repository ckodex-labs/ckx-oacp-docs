# OACP v1.1.0 — Wire Reference

> Derived, non-normative reading copy. The [canonical HTML](wire.html) governs. [Reading guide](llms.txt).

Find a field by message and tag, or an issue by number. Read these tables with the [processing rules](spec.html).

Each name is local to its package unless qualified. Fields follow proto3. The first column is the tag number or enum value. A field shows its schema name and type, any explicit cardinality and its oneof group. Members of a group are mutually exclusive. Signed JSON uses the lower camel case name shown beneath each differing schema name. Enumerations retain exact case. Presence on the wire alone cannot satisfy the processing rules.

## [oacp.v1](wire.html#v1)

[oacp/v1/handoff.proto](oacp/v1/handoff.proto)

### [HandoffCapsule](wire.html#v1-HandoffCapsule)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `api_version` `apiVersion` | `string` |
| `2` | `kind` | `string` |
| `3` | `metadata` | `CapsuleMetadata` |
| `4` | `origin` | `CapsuleOrigin` |
| `5` | `intent` | `CapsuleIntent` |
| `6` | `workspace` | `CapsuleWorkspace` |
| `7` | `security` | `SecurityProfile` |
| `8` | `evidence` | `EvidencePolicy` |

### [CapsuleMetadata](wire.html#v1-CapsuleMetadata)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `id` | `string` |
| `2` | `title` | `string` |
| `3` | `classification` | `string` |
| `4` | `labels` | `repeated string` |
| `5` | `protocol_version` `protocolVersion` | `string` |

### [CapsuleOrigin](wire.html#v1-CapsuleOrigin)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `surface` | `string` |
| `2` | `raw_chat_included` `rawChatIncluded` | `bool` |
| `3` | `redaction_profile` `redactionProfile` | `string` |

### [CapsuleIntent](wire.html#v1-CapsuleIntent)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `mode` | `string` |
| `2` | `summary` | `string` |
| `3` | `prompt_ref` `promptRef` | `string` |
| `4` | `acceptance_ref` `acceptanceRef` | `string` |

### [CapsuleWorkspace](wire.html#v1-CapsuleWorkspace)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `scm_provider` `scmProvider` | `string` |
| `2` | `repository` | `string` |
| `3` | `base_branch` `baseBranch` | `string` |
| `4` | `work_branch` `workBranch` | `string` |
| `5` | `allowed_paths` `allowedPaths` | `repeated string` |
| `6` | `denied_paths` `deniedPaths` | `repeated string` |

### [SecurityProfile](wire.html#v1-SecurityProfile)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `gal` | `uint32` |
| `2` | `secrets_allowed` `secretsAllowed` | `bool` |
| `3` | `network_policy` `networkPolicy` | `string` |
| `4` | `require_human_approval_for` `requireHumanApprovalFor` | `repeated string` |
| `5` | `denied_actions` `deniedActions` | `repeated string` |

### [EvidencePolicy](wire.html#v1-EvidencePolicy)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `required` | `repeated string` |
| `2` | `signed_receipt_required` `signedReceiptRequired` | `bool` |
| `3` | `slsa_required` `slsaRequired` | `bool` |
| `4` | `sbom_required` `sbomRequired` | `bool` |
| `5` | `ai_bom_required` `aiBomRequired` | `bool` |

### [TargetManifest](wire.html#v1-TargetManifest)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `repository` | `string` |
| `2` | `base_branch` `baseBranch` | `string` |
| `3` | `work_branch` `workBranch` | `string` |
| `4` | `allowed_paths` `allowedPaths` | `repeated string` |
| `5` | `denied_paths` `deniedPaths` | `repeated string` |

### [HandoffAuthorization](wire.html#v1-HandoffAuthorization)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `actor` | `string` |
| `2` | `approver` | `string` |
| `3` | `workspace` | `string` |
| `4` | `decision` | `string` |
| `5` | `reason` | `string` |
| `6` | `approved_at` `approvedAt` | `string` |

### [HandoffReceipt](wire.html#v1-HandoffReceipt)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `id` | `string` |
| `2` | `capsule_id` `capsuleId` | `string` |
| `3` | `digest` | `string` |
| `4` | `issued_at` `issuedAt` | `string` |
| `5` | `signature` | `optional string` |

### [EvaluateCapsuleRequest](wire.html#v1-EvaluateCapsuleRequest)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `capsule` | `HandoffCapsule` |
| `2` | `target` | `TargetManifest` |
| `3` | `actor` | `string` |
| `4` | `workspace` | `string` |

### [EvaluateCapsuleResponse](wire.html#v1-EvaluateCapsuleResponse)

oacp.v1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `authorized` | `bool` |
| `2` | `reason` | `string` |
| `3` | `receipt` | `optional HandoffReceipt` |

### [HandoffBrokerService](wire.html#v1-HandoffBrokerService)

oacp.v1 · service

| Method | Request | Response |
| --- | --- | --- |
| `EvaluateCapsule` | `EvaluateCapsuleRequest` | `EvaluateCapsuleResponse` |

## [Governed continuity · oacp.v1_1](wire.html#v1_1)

For new records use [oacp/v1_1/continuity.proto](oacp/v1_1/continuity.proto) with the [signed binding](spec.html#signed). DigestAlgorithm reserves number 1 and the name `DIGEST_ALGORITHM_SHA256`. Only value 2 is valid for use. The schemas use the standard protobuf Timestamp import where declared.

### [ContentReference](wire.html#v1_1-ContentReference)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `digest` | `Digest` |
| `2` | `size_bytes` `sizeBytes` | `optional uint64` |
| `3` | `media_type` `mediaType` | `string` |
| `4` | `locator` | `optional string` |

### [Digest](wire.html#v1_1-Digest)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `algorithm` | `DigestAlgorithm` |
| `2` | `value` | `bytes` |

### [DigestAlgorithm](wire.html#v1_1-DigestAlgorithm)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `DIGEST_ALGORITHM_UNSPECIFIED` |
| `2` | `DIGEST_ALGORITHM_SHA384` |

### [SignedRecordReference](wire.html#v1_1-SignedRecordReference)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `payload` | `ContentReference` |
| `2` | `envelope` | `ContentReference` |

### [PrincipalReference](wire.html#v1_1-PrincipalReference)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `trust_domain` `trustDomain` | `string` |
| `2` | `principal_id` `principalId` | `string` |

### [PolicyReference](wire.html#v1_1-PolicyReference)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `policy_id` `policyId` | `string` |
| `2` | `epoch` | `string` |
| `3` | `policy_snapshot` `policySnapshot` | `ContentReference` |

### [ExternalRecordReference](wire.html#v1_1-ExternalRecordReference)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `record` | `ContentReference` |
| `2` | `issuer` | `PrincipalReference` |

### [WorkIdentity](wire.html#v1_1-WorkIdentity)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `continuity_id` `continuityId` | `string` |
| `2` | `work_unit_id` `workUnitId` | `string` |
| `3` | `capsule_id` `capsuleId` | `string` |
| `4` | `revision` | `uint64` |
| `5` | `parents` | `repeated ContentReference` |

### [WorkIntent](wire.html#v1_1-WorkIntent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `objective` | `string` |
| `2` | `acceptance_criteria` `acceptanceCriteria` | `repeated AcceptanceCriterion` |
| `3` | `constraints` | `repeated string` |
| `4` | `standing_intent` `standingIntent` | `ExternalRecordReference` |

### [AcceptanceCriterion](wire.html#v1_1-AcceptanceCriterion)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `criterion_id` `criterionId` | `string` |
| `2` | `description` | `string` |
| `3` | `obligation_ids` `obligationIds` | `repeated string` |

### [SubjectBinding](wire.html#v1_1-SubjectBinding)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subject_id` `subjectId` | `string` |
| `2` | `git` | `GitRevision · oneof revision` |
| `3` | `artifact` | `ContentReference · oneof revision` |

### [GitRevision](wire.html#v1_1-GitRevision)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `object_format` `objectFormat` | `GitObjectFormat` |
| `2` | `commit_oid` `commitOid` | `bytes` |
| `3` | `tree_oid` `treeOid` | `bytes` |
| `4` | `branch_hint` `branchHint` | `optional string` |

### [GitObjectFormat](wire.html#v1_1-GitObjectFormat)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `GIT_OBJECT_FORMAT_UNSPECIFIED` |
| `1` | `GIT_OBJECT_FORMAT_SHA1` |
| `2` | `GIT_OBJECT_FORMAT_SHA256` |

### [DecisionRecord](wire.html#v1_1-DecisionRecord)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `decision_id` `decisionId` | `string` |
| `2` | `summary` | `string` |
| `3` | `source` | `ContentReference` |

### [ProgressClaim](wire.html#v1_1-ProgressClaim)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `claim_id` `claimId` | `string` |
| `2` | `summary` | `string` |
| `3` | `basis` | `ClaimBasis` |
| `4` | `observations` | `repeated ExternalRecordReference` |
| `5` | `verifier_result` `verifierResult` | `ExternalRecordReference` |

### [ClaimBasis](wire.html#v1_1-ClaimBasis)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `CLAIM_BASIS_UNSPECIFIED` |
| `1` | `CLAIM_BASIS_ASSERTED` |
| `2` | `CLAIM_BASIS_OBSERVED` |
| `3` | `CLAIM_BASIS_VERIFIED` |

### [EvidenceObligation](wire.html#v1_1-EvidenceObligation)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `obligation_id` `obligationId` | `string` |
| `2` | `description` | `string` |
| `3` | `evidence_type` `evidenceType` | `string` |
| `4` | `state` | `ObligationState` |
| `5` | `evidence` | `repeated ExternalRecordReference` |
| `6` | `assessment` | `ExternalRecordReference` |

### [ObligationState](wire.html#v1_1-ObligationState)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `OBLIGATION_STATE_UNSPECIFIED` |
| `1` | `OBLIGATION_STATE_OPEN` |
| `2` | `OBLIGATION_STATE_SUBMITTED` |
| `3` | `OBLIGATION_STATE_SATISFIED` |
| `4` | `OBLIGATION_STATE_REOPENED` |

### [HandoffRestrictions](wire.html#v1_1-HandoffRestrictions)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `prohibited_effects` `prohibitedEffects` | `repeated string` |
| `2` | `prohibited_resources` `prohibitedResources` | `repeated string` |
| `3` | `human_approval_required_for` `humanApprovalRequiredFor` | `repeated string` |
| `4` | `source_policies` `sourcePolicies` | `repeated PolicyReference` |
| `5` | `additional_constraints` `additionalConstraints` | `repeated ContentReference` |
| `6` | `workspace_paths` `workspacePaths` | `repeated WorkspacePathScope` |

### [WorkspacePathScope](wire.html#v1_1-WorkspacePathScope)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subject_id` `subjectId` | `string` |
| `2` | `allowed_paths` `allowedPaths` | `repeated string` |
| `3` | `denied_paths` `deniedPaths` | `repeated string` |

### [DisclosureProfile](wire.html#v1_1-DisclosureProfile)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `classification` | `string` |
| `2` | `recipient_trust_domain` `recipientTrustDomain` | `string` |
| `3` | `purpose` | `string` |
| `4` | `permitted_localities` `permittedLocalities` | `repeated string` |
| `5` | `retain_until` `retainUntil` | `google.protobuf.Timestamp` |
| `6` | `release_decision` `releaseDecision` | `ExternalRecordReference` |
| `7` | `handling_requirements` `handlingRequirements` | `repeated string` |

### [FidelityEntry](wire.html#v1_1-FidelityEntry)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `axis` | `FidelityAxis` |
| `2` | `status` | `FidelityStatus` |
| `3` | `detail` | `string` |

### [FidelityAxis](wire.html#v1_1-FidelityAxis)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `FIDELITY_AXIS_UNSPECIFIED` |
| `1` | `FIDELITY_AXIS_CONTEXT` |
| `2` | `FIDELITY_AXIS_SUBJECT` |
| `3` | `FIDELITY_AXIS_RESTRICTIONS` |
| `4` | `FIDELITY_AXIS_EVIDENCE` |
| `5` | `FIDELITY_AXIS_TOOLS` |
| `6` | `FIDELITY_AXIS_MODALITIES` |
| `7` | `FIDELITY_AXIS_RUNTIME_STATE` |

### [FidelityStatus](wire.html#v1_1-FidelityStatus)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `FIDELITY_STATUS_UNSPECIFIED` |
| `1` | `FIDELITY_STATUS_PRESERVED` |
| `2` | `FIDELITY_STATUS_PARTIAL` |
| `3` | `FIDELITY_STATUS_UNAVAILABLE` |
| `4` | `FIDELITY_STATUS_NOT_APPLICABLE` |

### [ContinuationCapsule](wire.html#v1_1-ContinuationCapsule)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `identity` | `WorkIdentity` |
| `2` | `source` | `PrincipalReference` |
| `3` | `created_at` `createdAt` | `google.protobuf.Timestamp` |
| `4` | `expires_at` `expiresAt` | `google.protobuf.Timestamp` |
| `5` | `intent` | `WorkIntent` |
| `6` | `subjects` | `repeated SubjectBinding` |
| `7` | `checkpoint` | `ContentReference` |
| `8` | `artifacts` | `repeated ContentReference` |
| `9` | `decisions` | `repeated DecisionRecord` |
| `10` | `claims` | `repeated ProgressClaim` |
| `11` | `obligations` | `repeated EvidenceObligation` |
| `12` | `unresolved_issues` `unresolvedIssues` | `repeated string` |
| `13` | `restrictions` | `HandoffRestrictions` |
| `14` | `disclosure` | `DisclosureProfile` |
| `15` | `fidelity` | `repeated FidelityEntry` |
| `16` | `disclosure_projection_digest` `disclosureProjectionDigest` | `Digest` |

### [HandoffOffer](wire.html#v1_1-HandoffOffer)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `offer_id` `offerId` | `string` |
| `2` | `idempotency_key` `idempotencyKey` | `string` |
| `3` | `nonce` | `bytes` |
| `4` | `sender` | `PrincipalReference` |
| `5` | `intended_receiver` `intendedReceiver` | `PrincipalReference` |
| `6` | `capsule` | `SignedRecordReference` |
| `7` | `purpose` | `string` |
| `8` | `issued_at` `issuedAt` | `google.protobuf.Timestamp` |
| `9` | `expires_at` `expiresAt` | `google.protobuf.Timestamp` |
| `10` | `requested_effect_classes` `requestedEffectClasses` | `repeated string` |

### [HandoffDisposition](wire.html#v1_1-HandoffDisposition)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `HANDOFF_DISPOSITION_UNSPECIFIED` |
| `1` | `HANDOFF_DISPOSITION_ACCEPTED_AS_DATA` |
| `2` | `HANDOFF_DISPOSITION_DEFERRED` |
| `3` | `HANDOFF_DISPOSITION_REJECTED` |
| `4` | `HANDOFF_DISPOSITION_QUARANTINED` |

### [HandoffDecision](wire.html#v1_1-HandoffDecision)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `decision_id` `decisionId` | `string` |
| `2` | `offer` | `ContentReference` |
| `3` | `capsule` | `ContentReference` |
| `4` | `receiver` | `PrincipalReference` |
| `5` | `disposition` | `HandoffDisposition` |
| `6` | `decided_at` `decidedAt` | `google.protobuf.Timestamp` |
| `7` | `issues` | `repeated ContinuityIssue` |

### [ContinuityIssue](wire.html#v1_1-ContinuityIssue)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `code` | `IssueCode` |
| `2` | `affected_id` `affectedId` | `string` |
| `3` | `detail` | `optional string` |

### [IssueCode](wire.html#v1_1-IssueCode)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `ISSUE_CODE_UNSPECIFIED` |
| `1` | `ISSUE_CODE_UNSUPPORTED_PROFILE` |
| `2` | `ISSUE_CODE_INVALID_RECORD` |
| `3` | `ISSUE_CODE_UNTRUSTED_ISSUER` |
| `4` | `ISSUE_CODE_WRONG_AUDIENCE` |
| `5` | `ISSUE_CODE_RELEASE_DENIED` |
| `6` | `ISSUE_CODE_EXPIRED` |
| `7` | `ISSUE_CODE_REVOKED` |
| `8` | `ISSUE_CODE_STALE_TRUST` |
| `9` | `ISSUE_CODE_REPLAY_CONFLICT` |
| `10` | `ISSUE_CODE_FIDELITY_LOSS` |
| `11` | `ISSUE_CODE_SUBJECT_MISMATCH` |
| `12` | `ISSUE_CODE_SUBJECT_UNAVAILABLE` |
| `13` | `ISSUE_CODE_EVIDENCE_UNAVAILABLE` |
| `14` | `ISSUE_CODE_POLICY_EPOCH_CHANGED` |
| `15` | `ISSUE_CODE_ADMISSION_REQUIRED` |
| `16` | `ISSUE_CODE_OWNERSHIP_IN_DOUBT` |
| `17` | `ISSUE_CODE_LINEAGE_CONFLICT` |

### [SubjectObservation](wire.html#v1_1-SubjectObservation)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subject_id` `subjectId` | `string` |
| `2` | `observed` | `SubjectBinding` |
| `3` | `match` | `SubjectMatch` |

### [SubjectMatch](wire.html#v1_1-SubjectMatch)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `SUBJECT_MATCH_UNSPECIFIED` |
| `1` | `SUBJECT_MATCH_MATCHED` |
| `2` | `SUBJECT_MATCH_MISMATCHED` |
| `3` | `SUBJECT_MATCH_UNAVAILABLE` |

### [ReconciliationEvent](wire.html#v1_1-ReconciliationEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subjects` | `repeated SubjectObservation` |
| `2` | `issues` | `repeated ContinuityIssue` |
| `3` | `open_obligation_ids` `openObligationIds` | `repeated string` |
| `4` | `destination_policies` `destinationPolicies` | `repeated PolicyReference` |
| `5` | `trust_status_records` `trustStatusRecords` | `repeated ExternalRecordReference` |

### [ActivationEvent](wire.html#v1_1-ActivationEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `reconciliation_receipt` `reconciliationReceipt` | `ContentReference` |
| `2` | `destination_admission` `destinationAdmission` | `ExternalRecordReference` |
| `3` | `fenced_lease` `fencedLease` | `ExternalRecordReference` |
| `4` | `effect_classes` `effectClasses` | `repeated string` |

### [ProgressEvent](wire.html#v1_1-ProgressEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `claims` | `repeated ProgressClaim` |
| `2` | `obligations` | `repeated EvidenceObligation` |
| `3` | `checkpoint` | `ContentReference` |
| `4` | `effect_receipts` `effectReceipts` | `repeated ExternalRecordReference` |

### [RevisionEvent](wire.html#v1_1-RevisionEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `successor_capsule` `successorCapsule` | `ContentReference` |
| `2` | `reconciliation_decision` `reconciliationDecision` | `ExternalRecordReference` |

### [CompletionReportEvent](wire.html#v1_1-CompletionReportEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `criterion_ids` `criterionIds` | `repeated string` |
| `2` | `evidence` | `repeated ExternalRecordReference` |
| `3` | `open_obligation_ids` `openObligationIds` | `repeated string` |

### [VerificationEvent](wire.html#v1_1-VerificationEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `completion_report` `completionReport` | `ContentReference` |
| `2` | `verifier_result` `verifierResult` | `ExternalRecordReference` |
| `3` | `outcome` | `VerificationOutcome` |

### [VerificationOutcome](wire.html#v1_1-VerificationOutcome)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `VERIFICATION_OUTCOME_UNSPECIFIED` |
| `1` | `VERIFICATION_OUTCOME_VERIFIED` |
| `2` | `VERIFICATION_OUTCOME_NOT_VERIFIED` |
| `3` | `VERIFICATION_OUTCOME_INCONCLUSIVE` |

### [ClosureEvent](wire.html#v1_1-ClosureEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `outcome` | `ClosureOutcome` |
| `2` | `closure_decision` `closureDecision` | `ExternalRecordReference` |
| `3` | `assessment` | `ExternalRecordReference` |
| `4` | `verification_receipt` `verificationReceipt` | `ContentReference` |

### [ClosureOutcome](wire.html#v1_1-ClosureOutcome)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `CLOSURE_OUTCOME_UNSPECIFIED` |
| `1` | `CLOSURE_OUTCOME_ACCEPTED` |
| `2` | `CLOSURE_OUTCOME_ABANDONED` |
| `3` | `CLOSURE_OUTCOME_SUPERSEDED` |

### [InterruptionEvent](wire.html#v1_1-InterruptionEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `kind` | `InterruptionKind` |
| `2` | `issues` | `repeated ContinuityIssue` |

### [InterruptionKind](wire.html#v1_1-InterruptionKind)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `INTERRUPTION_KIND_UNSPECIFIED` |
| `1` | `INTERRUPTION_KIND_INTERRUPTED` |
| `2` | `INTERRUPTION_KIND_IN_DOUBT` |
| `3` | `INTERRUPTION_KIND_CONFLICT` |

### [ExpiryEvent](wire.html#v1_1-ExpiryEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `deadline` | `google.protobuf.Timestamp` |

### [RevocationEvent](wire.html#v1_1-RevocationEvent)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `reason` | `RevocationReason` |
| `2` | `offer` | `ContentReference · oneof target` |
| `3` | `capsule` | `ContentReference · oneof target` |
| `4` | `destination_admission` `destinationAdmission` | `ExternalRecordReference · oneof target` |

### [RevocationReason](wire.html#v1_1-RevocationReason)

oacp.v1_1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `REVOCATION_REASON_UNSPECIFIED` |
| `1` | `REVOCATION_REASON_WITHDRAWN` |
| `2` | `REVOCATION_REASON_POLICY_CHANGED` |
| `3` | `REVOCATION_REASON_TRUST_WITHDRAWN` |
| `4` | `REVOCATION_REASON_SUPERSEDED` |

### [ContinuationReceipt](wire.html#v1_1-ContinuationReceipt)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `receipt_id` `receiptId` | `string` |
| `2` | `continuity_id` `continuityId` | `string` |
| `3` | `offer` | `ContentReference` |
| `4` | `capsule` | `ContentReference` |
| `5` | `decision` | `ContentReference` |
| `6` | `issuer` | `PrincipalReference` |
| `7` | `issued_at` `issuedAt` | `google.protobuf.Timestamp` |
| `8` | `predecessors` | `repeated ContentReference` |
| `9` | `reconciliation` | `ReconciliationEvent · oneof event` |
| `10` | `activation` | `ActivationEvent · oneof event` |
| `11` | `progress` | `ProgressEvent · oneof event` |
| `12` | `revision` | `RevisionEvent · oneof event` |
| `13` | `completion_report` `completionReport` | `CompletionReportEvent · oneof event` |
| `14` | `verification` | `VerificationEvent · oneof event` |
| `15` | `closure` | `ClosureEvent · oneof event` |
| `16` | `interruption` | `InterruptionEvent · oneof event` |
| `17` | `expiry` | `ExpiryEvent · oneof event` |
| `18` | `revocation` | `RevocationEvent · oneof event` |

### [InspectRequest](wire.html#v1_1-InspectRequest)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `capsule` | `SignedRecordReference` |

### [InspectResponse](wire.html#v1_1-InspectResponse)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `issues` | `repeated ContinuityIssue` |
| `2` | `fidelity` | `repeated FidelityEntry` |

### [OfferRequest](wire.html#v1_1-OfferRequest)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `offer` | `SignedRecordReference` |

### [OfferResponse](wire.html#v1_1-OfferResponse)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `decision` | `SignedRecordReference` |

### [ReportRequest](wire.html#v1_1-ReportRequest)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `receipt` | `SignedRecordReference` |

### [ReportResponse](wire.html#v1_1-ReportResponse)

oacp.v1_1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `recorded_receipt` `recordedReceipt` | `ContentReference` |

### [ContinuityService](wire.html#v1_1-ContinuityService)

oacp.v1_1 · service

| Method | Request | Response |
| --- | --- | --- |
| `Inspect` | `InspectRequest` | `InspectResponse` |
| `Offer` | `OfferRequest` | `OfferResponse` |
| `Report` | `ReportRequest` | `ReportResponse` |

## [Historical verification only · oacp.v3alpha1](wire.html#v3alpha1)

Retain [oacp/v3alpha1/continuity.proto](oacp/v3alpha1/continuity.proto) solely to interpret immutable history under the [historical policy](spec.html#signed). No live methods or new records. The original identifiers in capsule, offer, decision, receipt and disclosure projection order follow.

`application/vnd.ckodex.oacp.v3alpha1.capsule+json`

`application/vnd.ckodex.oacp.v3alpha1.offer+json`

`application/vnd.ckodex.oacp.v3alpha1.decision+json`

`application/vnd.ckodex.oacp.v3alpha1.receipt+json`

`application/vnd.ckodex.oacp.v3alpha1.disclosure-projection+json`

### [ContentReference](wire.html#v3alpha1-ContentReference)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `digest` | `Digest` |
| `2` | `size_bytes` `sizeBytes` | `optional uint64` |
| `3` | `media_type` `mediaType` | `string` |
| `4` | `locator` | `optional string` |

### [Digest](wire.html#v3alpha1-Digest)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `algorithm` | `DigestAlgorithm` |
| `2` | `value` | `bytes` |

### [DigestAlgorithm](wire.html#v3alpha1-DigestAlgorithm)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `DIGEST_ALGORITHM_UNSPECIFIED` |
| `1` | `DIGEST_ALGORITHM_SHA256` |

### [SignedRecordReference](wire.html#v3alpha1-SignedRecordReference)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `payload` | `ContentReference` |
| `2` | `envelope` | `ContentReference` |

### [PrincipalReference](wire.html#v3alpha1-PrincipalReference)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `trust_domain` `trustDomain` | `string` |
| `2` | `principal_id` `principalId` | `string` |

### [PolicyReference](wire.html#v3alpha1-PolicyReference)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `policy_id` `policyId` | `string` |
| `2` | `epoch` | `string` |
| `3` | `policy_snapshot` `policySnapshot` | `ContentReference` |

### [ExternalRecordReference](wire.html#v3alpha1-ExternalRecordReference)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `record` | `ContentReference` |
| `2` | `issuer` | `PrincipalReference` |

### [WorkIdentity](wire.html#v3alpha1-WorkIdentity)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `continuity_id` `continuityId` | `string` |
| `2` | `work_unit_id` `workUnitId` | `string` |
| `3` | `capsule_id` `capsuleId` | `string` |
| `4` | `revision` | `uint64` |
| `5` | `parents` | `repeated ContentReference` |

### [WorkIntent](wire.html#v3alpha1-WorkIntent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `objective` | `string` |
| `2` | `acceptance_criteria` `acceptanceCriteria` | `repeated AcceptanceCriterion` |
| `3` | `constraints` | `repeated string` |
| `4` | `standing_intent` `standingIntent` | `ExternalRecordReference` |

### [AcceptanceCriterion](wire.html#v3alpha1-AcceptanceCriterion)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `criterion_id` `criterionId` | `string` |
| `2` | `description` | `string` |
| `3` | `obligation_ids` `obligationIds` | `repeated string` |

### [SubjectBinding](wire.html#v3alpha1-SubjectBinding)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subject_id` `subjectId` | `string` |
| `2` | `git` | `GitRevision · oneof revision` |
| `3` | `artifact` | `ContentReference · oneof revision` |

### [GitRevision](wire.html#v3alpha1-GitRevision)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `object_format` `objectFormat` | `GitObjectFormat` |
| `2` | `commit_oid` `commitOid` | `bytes` |
| `3` | `tree_oid` `treeOid` | `bytes` |
| `4` | `branch_hint` `branchHint` | `optional string` |

### [GitObjectFormat](wire.html#v3alpha1-GitObjectFormat)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `GIT_OBJECT_FORMAT_UNSPECIFIED` |
| `1` | `GIT_OBJECT_FORMAT_SHA1` |
| `2` | `GIT_OBJECT_FORMAT_SHA256` |

### [DecisionRecord](wire.html#v3alpha1-DecisionRecord)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `decision_id` `decisionId` | `string` |
| `2` | `summary` | `string` |
| `3` | `source` | `ContentReference` |

### [ProgressClaim](wire.html#v3alpha1-ProgressClaim)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `claim_id` `claimId` | `string` |
| `2` | `summary` | `string` |
| `3` | `basis` | `ClaimBasis` |
| `4` | `observations` | `repeated ExternalRecordReference` |
| `5` | `verifier_result` `verifierResult` | `ExternalRecordReference` |

### [ClaimBasis](wire.html#v3alpha1-ClaimBasis)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `CLAIM_BASIS_UNSPECIFIED` |
| `1` | `CLAIM_BASIS_ASSERTED` |
| `2` | `CLAIM_BASIS_OBSERVED` |
| `3` | `CLAIM_BASIS_VERIFIED` |

### [EvidenceObligation](wire.html#v3alpha1-EvidenceObligation)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `obligation_id` `obligationId` | `string` |
| `2` | `description` | `string` |
| `3` | `evidence_type` `evidenceType` | `string` |
| `4` | `state` | `ObligationState` |
| `5` | `evidence` | `repeated ExternalRecordReference` |
| `6` | `assessment` | `ExternalRecordReference` |

### [ObligationState](wire.html#v3alpha1-ObligationState)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `OBLIGATION_STATE_UNSPECIFIED` |
| `1` | `OBLIGATION_STATE_OPEN` |
| `2` | `OBLIGATION_STATE_SUBMITTED` |
| `3` | `OBLIGATION_STATE_SATISFIED` |
| `4` | `OBLIGATION_STATE_REOPENED` |

### [HandoffRestrictions](wire.html#v3alpha1-HandoffRestrictions)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `prohibited_effects` `prohibitedEffects` | `repeated string` |
| `2` | `prohibited_resources` `prohibitedResources` | `repeated string` |
| `3` | `human_approval_required_for` `humanApprovalRequiredFor` | `repeated string` |
| `4` | `source_policies` `sourcePolicies` | `repeated PolicyReference` |
| `5` | `additional_constraints` `additionalConstraints` | `repeated ContentReference` |
| `6` | `workspace_paths` `workspacePaths` | `repeated WorkspacePathScope` |

### [WorkspacePathScope](wire.html#v3alpha1-WorkspacePathScope)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subject_id` `subjectId` | `string` |
| `2` | `allowed_paths` `allowedPaths` | `repeated string` |
| `3` | `denied_paths` `deniedPaths` | `repeated string` |

### [DisclosureProfile](wire.html#v3alpha1-DisclosureProfile)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `classification` | `string` |
| `2` | `recipient_trust_domain` `recipientTrustDomain` | `string` |
| `3` | `purpose` | `string` |
| `4` | `permitted_localities` `permittedLocalities` | `repeated string` |
| `5` | `retain_until` `retainUntil` | `google.protobuf.Timestamp` |
| `6` | `release_decision` `releaseDecision` | `ExternalRecordReference` |
| `7` | `handling_requirements` `handlingRequirements` | `repeated string` |

### [FidelityEntry](wire.html#v3alpha1-FidelityEntry)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `axis` | `FidelityAxis` |
| `2` | `status` | `FidelityStatus` |
| `3` | `detail` | `string` |

### [FidelityAxis](wire.html#v3alpha1-FidelityAxis)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `FIDELITY_AXIS_UNSPECIFIED` |
| `1` | `FIDELITY_AXIS_CONTEXT` |
| `2` | `FIDELITY_AXIS_SUBJECT` |
| `3` | `FIDELITY_AXIS_RESTRICTIONS` |
| `4` | `FIDELITY_AXIS_EVIDENCE` |
| `5` | `FIDELITY_AXIS_TOOLS` |
| `6` | `FIDELITY_AXIS_MODALITIES` |
| `7` | `FIDELITY_AXIS_RUNTIME_STATE` |

### [FidelityStatus](wire.html#v3alpha1-FidelityStatus)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `FIDELITY_STATUS_UNSPECIFIED` |
| `1` | `FIDELITY_STATUS_PRESERVED` |
| `2` | `FIDELITY_STATUS_PARTIAL` |
| `3` | `FIDELITY_STATUS_UNAVAILABLE` |
| `4` | `FIDELITY_STATUS_NOT_APPLICABLE` |

### [ContinuationCapsule](wire.html#v3alpha1-ContinuationCapsule)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `identity` | `WorkIdentity` |
| `2` | `source` | `PrincipalReference` |
| `3` | `created_at` `createdAt` | `google.protobuf.Timestamp` |
| `4` | `expires_at` `expiresAt` | `google.protobuf.Timestamp` |
| `5` | `intent` | `WorkIntent` |
| `6` | `subjects` | `repeated SubjectBinding` |
| `7` | `checkpoint` | `ContentReference` |
| `8` | `artifacts` | `repeated ContentReference` |
| `9` | `decisions` | `repeated DecisionRecord` |
| `10` | `claims` | `repeated ProgressClaim` |
| `11` | `obligations` | `repeated EvidenceObligation` |
| `12` | `unresolved_issues` `unresolvedIssues` | `repeated string` |
| `13` | `restrictions` | `HandoffRestrictions` |
| `14` | `disclosure` | `DisclosureProfile` |
| `15` | `fidelity` | `repeated FidelityEntry` |
| `16` | `disclosure_projection_digest` `disclosureProjectionDigest` | `Digest` |

### [HandoffOffer](wire.html#v3alpha1-HandoffOffer)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `offer_id` `offerId` | `string` |
| `2` | `idempotency_key` `idempotencyKey` | `string` |
| `3` | `nonce` | `bytes` |
| `4` | `sender` | `PrincipalReference` |
| `5` | `intended_receiver` `intendedReceiver` | `PrincipalReference` |
| `6` | `capsule` | `SignedRecordReference` |
| `7` | `purpose` | `string` |
| `8` | `issued_at` `issuedAt` | `google.protobuf.Timestamp` |
| `9` | `expires_at` `expiresAt` | `google.protobuf.Timestamp` |
| `10` | `requested_effect_classes` `requestedEffectClasses` | `repeated string` |

### [HandoffDisposition](wire.html#v3alpha1-HandoffDisposition)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `HANDOFF_DISPOSITION_UNSPECIFIED` |
| `1` | `HANDOFF_DISPOSITION_ACCEPTED_AS_DATA` |
| `2` | `HANDOFF_DISPOSITION_DEFERRED` |
| `3` | `HANDOFF_DISPOSITION_REJECTED` |
| `4` | `HANDOFF_DISPOSITION_QUARANTINED` |

### [HandoffDecision](wire.html#v3alpha1-HandoffDecision)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `decision_id` `decisionId` | `string` |
| `2` | `offer` | `ContentReference` |
| `3` | `capsule` | `ContentReference` |
| `4` | `receiver` | `PrincipalReference` |
| `5` | `disposition` | `HandoffDisposition` |
| `6` | `decided_at` `decidedAt` | `google.protobuf.Timestamp` |
| `7` | `issues` | `repeated ContinuityIssue` |

### [ContinuityIssue](wire.html#v3alpha1-ContinuityIssue)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `code` | `IssueCode` |
| `2` | `affected_id` `affectedId` | `string` |
| `3` | `detail` | `optional string` |

### [IssueCode](wire.html#v3alpha1-IssueCode)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `ISSUE_CODE_UNSPECIFIED` |
| `1` | `ISSUE_CODE_UNSUPPORTED_PROFILE` |
| `2` | `ISSUE_CODE_INVALID_RECORD` |
| `3` | `ISSUE_CODE_UNTRUSTED_ISSUER` |
| `4` | `ISSUE_CODE_WRONG_AUDIENCE` |
| `5` | `ISSUE_CODE_RELEASE_DENIED` |
| `6` | `ISSUE_CODE_EXPIRED` |
| `7` | `ISSUE_CODE_REVOKED` |
| `8` | `ISSUE_CODE_STALE_TRUST` |
| `9` | `ISSUE_CODE_REPLAY_CONFLICT` |
| `10` | `ISSUE_CODE_FIDELITY_LOSS` |
| `11` | `ISSUE_CODE_SUBJECT_MISMATCH` |
| `12` | `ISSUE_CODE_SUBJECT_UNAVAILABLE` |
| `13` | `ISSUE_CODE_EVIDENCE_UNAVAILABLE` |
| `14` | `ISSUE_CODE_POLICY_EPOCH_CHANGED` |
| `15` | `ISSUE_CODE_ADMISSION_REQUIRED` |
| `16` | `ISSUE_CODE_OWNERSHIP_IN_DOUBT` |
| `17` | `ISSUE_CODE_LINEAGE_CONFLICT` |

### [SubjectObservation](wire.html#v3alpha1-SubjectObservation)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subject_id` `subjectId` | `string` |
| `2` | `observed` | `SubjectBinding` |
| `3` | `match` | `SubjectMatch` |

### [SubjectMatch](wire.html#v3alpha1-SubjectMatch)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `SUBJECT_MATCH_UNSPECIFIED` |
| `1` | `SUBJECT_MATCH_MATCHED` |
| `2` | `SUBJECT_MATCH_MISMATCHED` |
| `3` | `SUBJECT_MATCH_UNAVAILABLE` |

### [ReconciliationEvent](wire.html#v3alpha1-ReconciliationEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `subjects` | `repeated SubjectObservation` |
| `2` | `issues` | `repeated ContinuityIssue` |
| `3` | `open_obligation_ids` `openObligationIds` | `repeated string` |
| `4` | `destination_policies` `destinationPolicies` | `repeated PolicyReference` |
| `5` | `trust_status_records` `trustStatusRecords` | `repeated ExternalRecordReference` |

### [ActivationEvent](wire.html#v3alpha1-ActivationEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `reconciliation_receipt` `reconciliationReceipt` | `ContentReference` |
| `2` | `destination_admission` `destinationAdmission` | `ExternalRecordReference` |
| `3` | `fenced_lease` `fencedLease` | `ExternalRecordReference` |
| `4` | `effect_classes` `effectClasses` | `repeated string` |

### [ProgressEvent](wire.html#v3alpha1-ProgressEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `claims` | `repeated ProgressClaim` |
| `2` | `obligations` | `repeated EvidenceObligation` |
| `3` | `checkpoint` | `ContentReference` |
| `4` | `effect_receipts` `effectReceipts` | `repeated ExternalRecordReference` |

### [RevisionEvent](wire.html#v3alpha1-RevisionEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `successor_capsule` `successorCapsule` | `ContentReference` |
| `2` | `reconciliation_decision` `reconciliationDecision` | `ExternalRecordReference` |

### [CompletionReportEvent](wire.html#v3alpha1-CompletionReportEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `criterion_ids` `criterionIds` | `repeated string` |
| `2` | `evidence` | `repeated ExternalRecordReference` |
| `3` | `open_obligation_ids` `openObligationIds` | `repeated string` |

### [VerificationEvent](wire.html#v3alpha1-VerificationEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `completion_report` `completionReport` | `ContentReference` |
| `2` | `verifier_result` `verifierResult` | `ExternalRecordReference` |
| `3` | `outcome` | `VerificationOutcome` |

### [VerificationOutcome](wire.html#v3alpha1-VerificationOutcome)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `VERIFICATION_OUTCOME_UNSPECIFIED` |
| `1` | `VERIFICATION_OUTCOME_VERIFIED` |
| `2` | `VERIFICATION_OUTCOME_NOT_VERIFIED` |
| `3` | `VERIFICATION_OUTCOME_INCONCLUSIVE` |

### [ClosureEvent](wire.html#v3alpha1-ClosureEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `outcome` | `ClosureOutcome` |
| `2` | `closure_decision` `closureDecision` | `ExternalRecordReference` |
| `3` | `assessment` | `ExternalRecordReference` |
| `4` | `verification_receipt` `verificationReceipt` | `ContentReference` |

### [ClosureOutcome](wire.html#v3alpha1-ClosureOutcome)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `CLOSURE_OUTCOME_UNSPECIFIED` |
| `1` | `CLOSURE_OUTCOME_ACCEPTED` |
| `2` | `CLOSURE_OUTCOME_ABANDONED` |
| `3` | `CLOSURE_OUTCOME_SUPERSEDED` |

### [InterruptionEvent](wire.html#v3alpha1-InterruptionEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `kind` | `InterruptionKind` |
| `2` | `issues` | `repeated ContinuityIssue` |

### [InterruptionKind](wire.html#v3alpha1-InterruptionKind)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `INTERRUPTION_KIND_UNSPECIFIED` |
| `1` | `INTERRUPTION_KIND_INTERRUPTED` |
| `2` | `INTERRUPTION_KIND_IN_DOUBT` |
| `3` | `INTERRUPTION_KIND_CONFLICT` |

### [ExpiryEvent](wire.html#v3alpha1-ExpiryEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `deadline` | `google.protobuf.Timestamp` |

### [RevocationEvent](wire.html#v3alpha1-RevocationEvent)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `reason` | `RevocationReason` |
| `2` | `offer` | `ContentReference · oneof target` |
| `3` | `capsule` | `ContentReference · oneof target` |
| `4` | `destination_admission` `destinationAdmission` | `ExternalRecordReference · oneof target` |

### [RevocationReason](wire.html#v3alpha1-RevocationReason)

oacp.v3alpha1 · enum

| Value | Symbol |
| --- | --- |
| `0` | `REVOCATION_REASON_UNSPECIFIED` |
| `1` | `REVOCATION_REASON_WITHDRAWN` |
| `2` | `REVOCATION_REASON_POLICY_CHANGED` |
| `3` | `REVOCATION_REASON_TRUST_WITHDRAWN` |
| `4` | `REVOCATION_REASON_SUPERSEDED` |

### [ContinuationReceipt](wire.html#v3alpha1-ContinuationReceipt)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `receipt_id` `receiptId` | `string` |
| `2` | `continuity_id` `continuityId` | `string` |
| `3` | `offer` | `ContentReference` |
| `4` | `capsule` | `ContentReference` |
| `5` | `decision` | `ContentReference` |
| `6` | `issuer` | `PrincipalReference` |
| `7` | `issued_at` `issuedAt` | `google.protobuf.Timestamp` |
| `8` | `predecessors` | `repeated ContentReference` |
| `9` | `reconciliation` | `ReconciliationEvent · oneof event` |
| `10` | `activation` | `ActivationEvent · oneof event` |
| `11` | `progress` | `ProgressEvent · oneof event` |
| `12` | `revision` | `RevisionEvent · oneof event` |
| `13` | `completion_report` `completionReport` | `CompletionReportEvent · oneof event` |
| `14` | `verification` | `VerificationEvent · oneof event` |
| `15` | `closure` | `ClosureEvent · oneof event` |
| `16` | `interruption` | `InterruptionEvent · oneof event` |
| `17` | `expiry` | `ExpiryEvent · oneof event` |
| `18` | `revocation` | `RevocationEvent · oneof event` |

### [InspectRequest](wire.html#v3alpha1-InspectRequest)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `capsule` | `SignedRecordReference` |

### [InspectResponse](wire.html#v3alpha1-InspectResponse)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `issues` | `repeated ContinuityIssue` |
| `2` | `fidelity` | `repeated FidelityEntry` |

### [OfferRequest](wire.html#v3alpha1-OfferRequest)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `offer` | `SignedRecordReference` |

### [OfferResponse](wire.html#v3alpha1-OfferResponse)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `decision` | `SignedRecordReference` |

### [ReportRequest](wire.html#v3alpha1-ReportRequest)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `receipt` | `SignedRecordReference` |

### [ReportResponse](wire.html#v3alpha1-ReportResponse)

oacp.v3alpha1 · message

| Tag | Field | Type |
| --- | --- | --- |
| `1` | `recorded_receipt` `recordedReceipt` | `ContentReference` |

### [ContinuityService](wire.html#v3alpha1-ContinuityService)

oacp.v3alpha1 · service

| Method | Request | Response |
| --- | --- | --- |
| `Inspect` | `InspectRequest` | `InspectResponse` |
| `Offer` | `OfferRequest` | `OfferResponse` |
| `Report` | `ReportRequest` | `ReportResponse` |
