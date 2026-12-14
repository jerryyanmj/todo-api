# Strategic and coherence review: todo-crud-endpoints

**Reviewer:** B (strategic lens; intent/standards coherence lens), autonomous design v2, round 1
**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit 6bf512e (whole document read)
**Inputs read:** brief `docs/briefs/todo-brief.md`; PDR-todo-crud-endpoint-WNE0 (graph, accepted v1); CIR-todo-crud-api-1C7T (graph, v3); Feature criteria (`query_criteria todo-crud-endpoints`, 7 confirmed operator-authored criteria); Epic d46f661f criteria (exit criterion ec-bfdda7f9a2f6, named owner jerry.yan@accenture.com); `query_standards` (go); `query_context_package(stage: design)`; `internal/api/router.go`.

## Verdict

**strategic: MINOR_RISK**

The SDD delivers the PDR's intent with no scope widening of substance: exactly five endpoints, in-memory store, one package (`internal/api`), standard library only, no persistence, auth, paging, PUT, shipped OpenAPI or deployment. The OpenAPI text is explicitly marked "design contract; not shipped", which honours the "OpenAPI documentation" exclusion. The two-Story partition matches the brief's suggestion and the PDR's "one Feature, one pull request". The risks are about the trial bar, not the product: one pinned reading (C-1) contradicts the literal text of a confirmed, owner-authored Feature criterion, and a verifier or the PDR owner reading that criterion literally would turn a correct build into rework, which the trial counts as a human intervention. Three smaller items follow.

## Findings

| # | Severity | Title | Finding id |
|---|---|---|---|
| 1 | medium | C-1 reading ({} leaves updated_at unchanged) contradicts the literal text of confirmed criterion fc-f1239a3c5408 and needs owner ratification | Finding-c-1-reading-NXG5 |
| 2 | low | Stdlib-only module test makes a trial-scoped constraint permanent (three-sprint regret) | Finding-stdlib-only-module-05X8 |
| 3 | low | C-2 case-sensitive key matching adds a hand-rolled decoder the PDR does not require | Finding-c-2-case-5BN6 |
| 4 | low | Client summary omits the C-6/C-7 readings and the pinned error messages, and overclaims merge enforcement; Epic exit criterion ec-bfdda7f9a2f6 is never traced | Finding-client-summary-omits-ZSCD |

### 1. C-1 reading contradicts the literal text of confirmed criterion fc-f1239a3c5408 (medium)

**Evidence.** SDD §Contract readings row C-1: `a PATCH with no present field ({}, all-null, or unknown fields only) changes nothing, updated_at included`; §Request outcome table U8: `the Todo, byte-for-byte unchanged | updated_at not changed`; scenario fc-f1239a3c5408 S2 asserts `a body equal to the Todo before the request, updated_at included`. The confirmed, operator-authored Feature criterion fc-f1239a3c5408 reads: `{} returns the todo unchanged, ... and updated_at is set on every successful PATCH`. The PDR Endpoint Contract carries both sentences. The Epic exit criterion ec-bfdda7f9a2f6 (named owner jerry.yan@accenture.com) is judged on "behaving exactly as the idea record's endpoint contract states".

**Analysis.** The PDR's two sentences genuinely conflict for `{}`; neither reading satisfies both literally. The Designer's reading is defensible and is honestly disclosed (first judgment call in the client summary; §Assumptions and risks "C-1 reading"). Resolving it in design is consistent with the PDR, which rejected "leave the endpoint contract to design" because design would stop to ask. But the reading is a decision about the owner's contract, and the criterion text the verifier and the owner will check against still says "every successful PATCH". Three-sprint (here: seven-day) regret: a verifier or acceptance reading of fc-f1239a3c5408 against the U8 test reports a failure; a fix round or a person editing code is then a trial intervention. The reading also applies to all-null and unknown-fields-only bodies, which widens the "empty body" sentence beyond `{}`; that is reasonable but is a further interpretation.

**Recommendation.** Keep the reading only with explicit owner ratification at the design-approval point (an approval point under the PDR, so not an intervention): reword the first judgment call in `docs/sdd/todo-crud-endpoints-sdd.md` §Summary for the client so it states plainly that approving the design accepts this reading of the owner's contract and of criterion fc-f1239a3c5408, and name the alternative (updated_at moves on `{}`) and its one-row consequence (U8 and scenario S2 flip). The Team Lead should carry it to the owner as a recorded owner reading (or a criterion-change proposal on fc-f1239a3c5408) before handoff, so the verifier reads a criterion that agrees with U8.

### 2. Stdlib-only module test makes a trial-scoped constraint permanent (low)

**Evidence.** §Test plan `internal/api#TestModuleUsesStandardLibraryOnly`: `go.mod carries no require directive and every import of every non-test Go file in internal/api is a standard-library path`; fc-8e8ed9eef694 S2: `go.mod has no require directive`. The PDR constraint it enforces is scope-bounded: "NEVER add a database dependency in this scope" and "use only the Go standard library" for this Feature.

**Analysis.** The test ships in the repository and outlives the trial. The CIR's Day-30 framing says todo-api "gains a working, tested CRUD surface to build later trials on". The first later Feature that adds any dependency anywhere in the module fails Go Gate on a test whose purpose was this Feature's acceptance. Someone must then delete or rewrite a guard test, which on a later Builder trial is either an intervention or a scope question. The constraint can be verified at merge without a permanent guard. Minor: ST-5 S3 allows "the module's own path" while fc-8e8ed9eef694 S2 says "every import path is a standard-library path".

**Recommendation.** In `docs/sdd/todo-crud-endpoints-sdd.md`, either replace `TestModuleUsesStandardLibraryOnly` with a Phase G diff check (as the SDD already does for "router_test.go unchanged"), or keep the test but drop the `go.mod` "no require" assertion, limit it to imports of non-test files in `internal/api`, and state in the SDD that the test is trial-scoped and expected to be removed by the first Feature that legitimately adds a dependency. Align the ST-5 S3 and fc-8e8ed9eef694 S2 wording on the module's own path.

### 3. C-2 case-sensitive key matching adds a hand-rolled decoder the PDR does not require (low)

**Evidence.** §Contract readings C-2: `Keys match exactly and case-sensitively; "Title" is an unknown field and is ignored`; ST-3 S3 pins `{"Title": "x"}` → 400 `title is required`; §Delegated decisions lists `map[string]json.RawMessage, json.Decoder with Token, or other`.

**Analysis.** The PDR says only "Unknown JSON fields are ignored". Go's default (case-insensitive) struct decoding satisfies that sentence too: under it "Title" is a known field, not an unknown one. C-2 is therefore an added strictness the owner never asked for, and it is the main reason the design needs a hand-rolled decoder instead of a struct with pointer fields (which already gives null-as-absent, and wrong-type 400 through `json.UnmarshalTypeError`). On a trial scored on first-run success, every extra piece of bespoke parsing is failure surface. Not a scope breach and not a contract violation; a judgment the design could make the other way at lower cost. It is disclosed in the client summary.

**Recommendation.** Reconsider C-2 in `docs/sdd/todo-crud-endpoints-sdd.md`: adopt `encoding/json` default key matching (struct with `*string`/`*bool` fields, plus a pre-check for a non-object body to keep C-3), drop ST-3 S3 and the `Title key` case from `TestCreateTodoRejectsInvalidBodies`, and remove the judgment call from the client summary. If the Designer keeps C-2, record the rationale beyond "the standard tool would otherwise accept it", since accepting it is also contract-conformant.

### 4. Client summary gaps; Epic exit criterion not traced (low)

**Evidence.** §Summary for the client lists five judgment calls (C-1, C-2, C-3, C-5, C-4) but not C-7 (`For a POST, completed given with a wrong type | 400 (P6)`, which the SDD itself says the PDR states only for PATCH) or C-6, and does not mention that the design fixes seven client-visible error messages the PDR left open (`title is required`, `request body must be a JSON object`, etc.). "What happens next" says the pull request `merges only with the CI check green`, while the honesty points say `Builder's own identity may bypass the required check ... confirmed after the merge ... not enforced at merge time`. The SDD never names Epic exit criterion ec-bfdda7f9a2f6; its coverage table maps Feature criteria only, and no criterion or SDD line accounts for the "no human intervention outside the defined approval points" clause.

**Analysis.** The summary is plain and mostly good; these are completeness and consistency nits that matter because the owner approves from the summary. C-7 is the clearest case of the design deciding something the PDR is silent on; it is the right call (silently accepting `"completed": "yes"` would be worse) and is consistent with the PDR's PATCH rule, so it belongs in the list, not in a re-decision. The intervention clause of ec-bfdda7f9a2f6 is a process property no Story can discharge; it is discharged by the owner's intervention Findings list (PDR Compliance), and the SDD should say so in one line so the coverage reading of the Epic is not left implicit.

**Recommendation.** In `docs/sdd/todo-crud-endpoints-sdd.md` §Summary for the client, add C-7 (and the one-line note that the design fixes the error message wording) to the judgment calls; change "merges only with the CI check green" to "is expected to merge with the CI check green, confirmed from the check's record after merge". In §Stories coverage (or §Acceptance criteria), add one line: ec-bfdda7f9a2f6 is discharged by fc-089ed27aeddb..fc-8e8ed9eef694 for behaviour and merge, and by the PDR's intervention-Finding record (owner: jerry.yan@accenture.com) for the no-intervention clause, which this Feature's code cannot discharge.

## Strategic lens

- **PDR intent, scope.** Delivered as specified. Out-of-scope list in §Intent and scope repeats the PDR Excludes verbatim and adds concrete consequences (no request-size cap, no title-length cap, no Content-Type check). This is correct application of "input validation beyond the Endpoint Contract" excluded; the unbounded body is honestly named as a risk rather than fixed. No new package, file outside `internal/api`, dependency or CI change.
- **Pinned readings against the PDR.**
  - C-1 (`{}` leaves updated_at): see Finding 1. The PDR conflicts with itself; resolving it is in the PDR's spirit, but it needs owner ratification.
  - C-2 (case-sensitive keys): see Finding 3. Conformant, unrequested strictness.
  - C-3 (non-object body 400): honours the PDR's "wrong JSON type returns 400"; a `null` or `[]` body is the wrong type for the request object. Treating it as `{}` would turn a client error into a silent 200. No finding.
  - C-7 (POST wrong-type completed 400): consistent with the PDR's PATCH rule and with "Malformed JSON returns 400"; the alternative (silently ignore or coerce) would be worse. Only a disclosure gap (Finding 4).
  - C-4, C-5, C-6: low-stakes, sensible, each changes an observable but makes no product decision the owner would plausibly want back.
- **Three-sprint regret check.** (a) C-1 misread at verification (Finding 1); (b) the permanent stdlib guard test blocking the next Feature (Finding 2); (c) the single-package layout was the owner's explicit choice at /bld-challenge against the recommended `internal/todo` split; the SDD records it and the CIR calls the Feature disposable, so later restructuring is a known, accepted cost, not a design regret. The in-memory store behind an unexported concrete type is the right size: a later persistent store would replace it, and no interface is worth introducing now.
- **Story partition.** Two Stories as the brief suggested: store (with unit and race tests), then handlers plus router and module tests, both in one lane and one pull request; the dependency is build order only. The cross-Story seam (store surface) is pinned in §Data model. Sound; no finding. Work packages: 2, well under the ceiling.
- **Epic exit ec-bfdda7f9a2f6.** Behaviour is covered through the seven Feature criteria; "merged by Builder with Go Gate green" is covered by fc-8e8ed9eef694 and the observation row `obs/todo-crud-endpoints/go-gate-green-at-merge`, which honestly detects (not prevents) a bypassed merge. The "idea record's endpoint contract" (CIR) is textually identical to the PDR's. The no-intervention clause is untraced (Finding 4). "Exactly as the contract states" is where C-1 bites (Finding 1).
- **Client summary quality.** Plain, short sentences, no internal jargon beyond "Stories" and "Builder", honest about the unrun readiness scan and the merge-check bypass. Gaps in Finding 4.
- **Epic runtime check.** Single-Feature Epic; the Epic Outcome carries no `## Runtime` artifact or `runtime_` properties, and the SDD's §Operational design uses the NONE escape with a real reason (deployment is excluded). Nothing to compare.

## Coherence lens

- **Brief intent end to end.** The brief's §4a behaviours, §4b rules, §5a approach and §5c constraints each map to a pinned SDD section (§Request outcome table, §Invariants, §Implementation constraints, I-8). The brief's §4a states "updated_at is set on every successful PATCH" without qualification; the SDD's C-1 departs from that literal text (Finding 1).
- **Standards.** `query_standards(language: go)` returns only the two governing records (CIR, PDR); no registered patterns or anti-patterns exist on this tenant. The SDD's conventions (Go 1.22 method-and-path ServeMux patterns, reuse of `writeJSON`, `{"error": msg}` body, injected clock for tests) follow the existing code in `internal/api/router.go` and the PDR.
- **First-occurrence conventions worth a standard.** The `{"error": "<message>"}` error body plus "router-generated 404/405 stay plain text" is the tenant's first API error convention. It is fixed by the PDR, so no standard is needed for this trial; if the tenant outlives the trial, it is the natural first `api`/`error_handling` standard. Not registered as a finding: the PDR already governs it and the Feature is declared disposable.
- **Architecture guidance.** `query_context_package(stage: design)` reports `guidance_delivery.state: disabled`, and the checkout has no `docs/nexus-*.md`. The tenant declares no architecture guidance for the design stage. The SDD correctly carries no `## Architecture guidance` section.
- **Record proposals.** The SDD carries no `record_proposal` row; nothing to review.

## Re-review round 1

**Scope:** converge re-review of `git diff 6bf512e cef1a88 -- docs/sdd/todo-crud-endpoints-sdd.md`, the loci of my four round-1 findings, and the pinned surfaces (contracts, invariants, acceptance criteria). I also read the Team Lead's act-then-tell Comment b50f824a on the Feature (option `updated-at-on-every-patch`, flippable by the owner at design approval) and the seven Feature criteria (`query_criteria`, unchanged, all confirmed).

**Verdict: strategic: MINOR_RISK.** All four round-1 findings are fixed in the SDD. One new low finding remains: a single overclaiming sentence in the client summary. The C-1 choice is now honest and pinned. The design keeps the universal clause of fc-f1239a3c5408 literally true and bends only the softer "unchanged" wording. The leftover strategic risk is ratification: the owner should confirm or flip C-1 at design approval, which is an existing approval point, so the trial does not count it as an intervention. The SDD names that path in three places.

| Finding | Severity | Round-1 status | Evidence |
|---|---|---|---|
| Finding-c-1-reading-NXG5 | medium | FIXED | C-1 now reads `Every PATCH that returns 200 sets updated_at ... "returns the todo unchanged" means title and completed are unchanged`. U8, the store rule, ST-1, fc-f1239a3c5408 S2 and both test rows agree. The client summary's first judgment call names the conflict, the chosen reading and the alternative, and says the owner can switch at row C-1. §Assumptions lists every row that follows a flip. |
| Finding-stdlib-only-module-05X8 | low | FIXED | The `go.mod` "no require" assertion is gone. The test reads only non-test files of `internal/api`, and the SDD calls it `trial-scoped`. ST-5 S3, fc-8e8ed9eef694 S3/S4 and I-9 now share one predicate (`first path element contains no .`). |
| Finding-c-2-case-5BN6 | low | FIXED | C-2 now uses `json.Unmarshal` into a `*string`/`*bool` struct with default key matching. The `Title` scenario and the summary judgment call are removed, and the hand-rolled decoder delegation is replaced. |
| Finding-client-summary-omits-ZSCD | low | FIXED | The summary adds C-7 (`done flag that is not true or false ... is refused`), the error-wording line and the first-wrong-type line. "What happens next" now reads `expected to merge ... confirmed from their records`. ec-bfdda7f9a2f6 is traced in both the summary and §Stories, with the no-intervention clause traced to the owner's intervention-Finding record. |
| Finding-client-summary-says-355R | low | NEW | The summary's Decisions line still says `implements its endpoint contract exactly and contradicts nothing in it`, but row C-1 reads one of the contract's two conflicting PATCH `{}` sentences non-literally. |

### C-1 judgment (Finding-c-1-reading-NXG5)

The Team Lead's choice is the better of the two readings for a trial judged by a verifier. "Every successful PATCH" is a universal claim that a test can check mechanically. "Returns the todo unchanged" is natural language, and reading it as "title and completed unchanged" is a reasonable narrowing. The SDD is open about it: the summary says `this reading honours the second rule literally` and names the flip. The C-1 "Why" column lists the rows that follow a flip, and §Assumptions repeats them, adding the two test rows. The act-then-tell Comment correctly calls it a two-way door. Two things are still open, and neither belongs to the Designer. First, the criterion text was not changed and no owner reading was recorded. That is the Team Lead's job at Phase 5 or design approval, and the Comment points there. Second, the summary's Decisions line overclaims (new finding 355R). Small point: the client summary says "row C-1" without naming criterion fc-f1239a3c5408. That is acceptable, because it names the product decision's two sentences, which is how the owner knows the rule.

### New material: scope check

- **Row C-8 and the reordered 400 rows (P3–P6, U4–U6).** This adds no scope. It fills a gap the PDR leaves open (the PDR orders no two body errors), and it follows from the simpler decoder that 5BN6 asked for: `json.Unmarshal` reports the first type error and leaves the field nil, so type errors must be checked before presence. Every outcome stays a 400 with a pinned `{"error": ...}` body, so fc-089ed27aeddb ("an empty or missing title returns 400 with an {"error": ...} body") and fc-f1239a3c5408 still hold. One behaviour is visible to clients: `{"completed": "yes"}` with no title now returns `completed must be a boolean`, not `title is required` (ST-3 S3). The summary's line `the error names the first of them` covers the case of several wrong-type fields but not type-before-presence. I am not raising a finding for this: both answers are contract-conformant 400s and the owner would not plausibly want this back.
- **Observation split (verifier before merge, acceptance lane after).** This makes the existing merge clause honest and adds no product scope. The NONE escape in §Operational design is still truthful.
- **Phase G diff checks.** One-time, never shipped. They back the placement and `go.mod` clauses without adding a permanent guard, which matches the intent of 05X8.

### Client summary as a whole

It is plain and short, and more honest than in round 1. It covers the merge-bypass and checked-from-records point, the Epic trace and every judgment call. Remaining gap: the Decisions line overclaims (355R). Minor jargon ("row C-1", "the rows that cite it") is acceptable for an owner who reads the SDD tables.

### Three-sprint residue

`TestModuleUsesStandardLibraryOnly` still rejects any import of another package of this module from `internal/api`, so a later Feature that splits `internal/api` (for example into the `internal/todo` layout the owner declined at challenge) would have to delete or rewrite it. The SDD calls the test trial-scoped and the CIR calls the Feature disposable, so a later restructuring would edit that test anyway. No finding.

### Findings this round

- Finding-client-summary-says-355R (low, contradiction, fix_locus design): the client summary claims the design "contradicts nothing" in the endpoint contract while C-1 bends one of the contract's conflicting PATCH `{}` sentences. Recommendation: in `docs/sdd/todo-crud-endpoints-sdd.md` §Summary for the client, reword the Decisions line to say the design implements the contract and, where two sentences conflict (empty update), follows the first judgment call's reading, which the owner confirms or flips at design approval.

## Re-review round 2

**Scope:** converge re-review of `git diff 991e319 c83a328 -- docs/sdd/todo-crud-endpoints-sdd.md` (commits 4aa7205, d13fd9e, c83a328): the client summary, the re-binding of the merge observation to `producer: integration_verify`, the transcription of minted Story criterion ids, the rewritten acceptance scenarios, and the corrected C-8 rationale. I read only the changed sections and the locus of Finding-client-summary-says-355R. That finding was still `OPEN` in the graph when I read it (`query_node`), and I leave it open for the lane to resolve.

**Verdict: strategic: ALIGNED.** Finding-client-summary-says-355R is fixed. The client summary is still plain and honest, and it agrees with the SDD body. No new finding. The only strategic item left is the owner confirming or flipping C-1 at design approval. That approval step already exists, and the SDD names it.

| Finding | Severity | Round-2 status | Evidence |
|---|---|---|---|
| Finding-client-summary-says-355R | low | FIXED | The Decisions line no longer says `implements its endpoint contract exactly and contradicts nothing in it`. It now reads: `this design implements its endpoint contract, but two of its sentences about an update with an empty body {} ("returns the item unchanged" and "last updated is set on every successful update") pull against each other; the design reads "unchanged" as title and done-flag unchanged and still sets the last-updated time, and the owner may choose the other reading (contract reading C-1).` This matches the first judgment call, row C-1 and U8. |

### Client summary after the changes

- **Honest and consistent.** The merge bullet now matches §Test plan line 591, §Operational design and §Risks "Merge check bypass". The verifier reads Go Gate on the head commit before the merge. After the merge, the Epic integration verification records who merged from the forge's merged pull-request record (backed up by the conductor close-out record), and the acceptance stage reads that record. "Detected, not prevented" still holds everywhere it appears. "What happens next" (`confirmed from their records as described above`) still points at that bullet correctly.
- **Plain.** The merge bullet is now one long sentence and adds the phrase "the Epic's integration check". It can still be read without internal terms. Shortening it is optional and not a finding.
- **One wording drift, not a finding.** Scenario S2 of fc-8e8ed9eef694 still says `the acceptance lane reads the conductor close-out record ... then the record shows the merge to main performed by Builder's identity`. The summary and line 591 say the acceptance lane reads the integration-verify observation, which uses the close-out record as backing evidence. These do not conflict, because the same graph fact backs both paths. The scenario text is transcribed from the minted criterion (d13fd9e, criterion revision 2), so making it match the new binding would need a criterion revision, not an SDD edit. The lane may align the two at Phase 5 if it wants to. The owner sees the same claim either way.
- **Dependency worth noting (Reviewer A's lens, mentioned once).** The after-merge fact now depends on the Epic's integration verification running for this single-member Epic. If that stage does not run for single-member Epics, the S2 evidence would still be available directly from the close-out record. So there is no strategic exposure, and I raise no finding.

### Scope check

- **Re-binding to `integration_verify`.** This only moves which surface records an after-merge fact. It adds no product behaviour, file, dependency or deployed surface. The NONE escape in §Operational design is still true.
- **Minted Story criterion ids (st-…).** The ids are renamed and the statements are unchanged. The coverage table maps the same Story criteria to the same Feature criteria as in round 1.
- **Rewritten scenarios.** Each `negative: true` scenario now states the forbidden outcome, and new positive scenarios cover what were negative 400/404 cases. Every scenario is still inside the request outcome table and the PDR contract. The extra scenarios (st-0022d0091b9f S3 all-nil update, st-d909e0c823c0 S4 404-before-validation, st-f789b50d73ae S4 non-JSON fallbacks) repeat rules already pinned in round 1 (U8, U1, ServeMux fallbacks). No widening.
- **C-8 rationale.** This is a factual fix: a wrong-typed member decodes to a non-nil zero value, so type is checked before emptiness. The behaviour is unchanged. My round-1 note quoted the old wording (`leaves the field nil`). The corrected reason supports the same ordering more strongly.

### Findings this round

None new.
