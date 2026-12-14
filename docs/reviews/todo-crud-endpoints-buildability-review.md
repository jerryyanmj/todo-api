# Buildability / completeness review: todo-crud-endpoints

**Reviewer:** Reviewer A (buildability lens, simulated-builder mandate)
**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit 6bf512e (whole document, first round)
**Governing record:** PDR-todo-crud-endpoint-WNE0
**Brief:** `docs/briefs/todo-brief.md`
**Verdict:** NEEDS_WORK (round 1); ACCEPTABLE (round 1 re-review); current: NEEDS_WORK, see "Re-review round 2"

## Verdict

NEEDS_WORK. Read as the builder, the two Stories can be built without asking: the store seam is pinned in Go, the request outcome table decides every status and message, and the pseudocode fixes evaluation order. One unresolved decision remains, and it touches an acceptance criterion: the "merges to main by Builder with Go Gate green" clause of fc-8e8ed9eef694 is assigned to the verifier, but the verifier runs before the merge, so nothing can produce that evidence when it is read. There are also two low findings.

## Findings

| # | Finding | Severity | Title |
|---|---|---|---|
| 1 | Finding-fc-8e8ed9eef694-merge-6C15 | medium | fc-8e8ed9eef694 merge clause has no producer that can observe it; observation row binds to the pre-merge verifier |
| 2 | Finding-module-test-import-QVXN | low | Module-test import rule disagrees between fc-8e8ed9eef694 S2 and ST-5 S3, and its stdlib predicate is unstated |
| 3 | Finding-no-vague-language-K1VY | low | no_vague_language risk: three uses of "may" in the SDD body |

### 1. fc-8e8ed9eef694 merge clause has no producer (medium)

**Evidence.**
- §Test plan observation row: `producer: verifier`, evidence "the forge check-run record named Go Gate with conclusion success on the merged pull request's head commit, and the pull request's merged-by identity".
- §Summary for the client: "'merged with the check green' is confirmed after the merge from the check's record".
- §Assumptions and risks: "the observation row reads the check-run conclusion after merge".
- §Stories coverage table: `| fc-8e8ed9eef694 | ST-5 |`.

**Analysis.** This answers the Designer's flagged point (4). An observation row is the right row kind for a fact no test can produce. But the producer named is the verifier, which judges the attempt before the merge. The PR's merged-by identity does not exist at that moment, and the SDD itself places the confirmation "after the merge". Nothing else can produce it either: there is no post-merge Story, no `## Post-merge observations` section, and the `NONE - NO RUNTIME SURFACE` escape declares no signal. ST-5, the only Story criterion mapped to fc-8e8ed9eef694, covers router fallbacks and standard-library imports. It does not cover the merge, the Go Gate conclusion, or the "store and handlers in internal/api" placement clause. The placement clause is checked by no row; `owns_files` constrains the build but is not evidence. How to discharge the merge clause is a choice that affects an acceptance criterion, so it is recorded as UD-1.

**Required cure (pick one, and make the SDD agree with itself).**
- Option (a): Narrow the verifier observation to the pre-merge fact (Go Gate concluded success on the PR head commit). Bind the merged-by-Builder fact to a named post-merge producer: a post-merge observation, kind `graph`, producer `foreman`, record path under `docs/build/todo-crud-endpoints/`, or the conductor close-out record named explicitly.
- Option (b): Propose a criterion change on fc-8e8ed9eef694 that leaves the merge fact to the trial's own evidence (the PDR's Compliance section already names "the merged PR, the Go Gate run").

In both cases, add a placement check (a test or a Phase G diff check) and correct the coverage table.

### 2. Module-test import rule inconsistent (low)

fc-8e8ed9eef694 S2 says "every import path is a standard-library path". ST-5 S3 and the row `internal/api#TestModuleUsesStandardLibraryOnly` say "a standard-library path or the module's own path". The predicate for "standard library" is not delegated or pinned. Cure: one wording in both places, plus a bounded rule (the first path element contains no `.`).

### 3. no_vague_language risk (low, confidence 5)

The SDD uses "may" in three places: line 23 "identity may bypass", line 602 "`list` may cost time", and line 616 "identity may bypass". The `checkNoVagueLanguage` pattern list is not in the runner image, so this could not be confirmed. Reword the three sentences to remove the risk.

## Unresolved decisions

Current register (rewritten at the enactment check after the decision authority's `keep-wording` ruling, SDD at commit a7d1431).

<!-- ud-register:v1 -->

NONE - NO UNRESOLVED DECISIONS

UD-1 (Finding-merged-main-by-RSJC) is closed by the decision authority's ruling `keep-wording` on escalation 9c58b2b1-c5b7-4689-875d-e7fa2308f090: the requirement keeps its wording, the unbindable observation row is removed, and the merge clause is judged at acceptance from the merged pull request and the conductor close-out record, carried at Epic level by ec-bfdda7f9a2f6.

**Considered and not registered as a UD:**
- **C-1, PATCH `{}` and `updated_at`.** Pinned, and it agrees with fc-f1239a3c5408. The summary now discloses the reading (Finding-client-summary-says-355R is fixed).
- **C-8 ordering.** Pinned, and the rationale is now correct.

## Delegated decisions audit

The 11 entries were audited, and every one is a genuine micro-choice with a bounding constraint:

| Entry | Bound | Verdict |
|---|---|---|
| Mutex kind | I-3, I-4, `go test -race` | bounded micro-choice |
| Store internals | I-1, I-2, §Data model semantics | bounded micro-choice |
| Counter type | I-1 decimal rendering from "1" | bounded micro-choice |
| Body decoding technique | C-2, C-3, pseudocode order | bounded micro-choice |
| Error-writing helper | I-5, calls `writeJSON` | bounded micro-choice |
| PATCH existence check method | U1, I-4, no exported symbol | bounded micro-choice |
| Clock-injecting constructor | I-8, `NewRouter()` signature kept | bounded micro-choice |
| Handler decomposition | request outcome table, no exported symbol | bounded micro-choice |
| Test file split | test-plan ids name top-level functions | bounded micro-choice |
| Fake clock design | deterministic, advances only on demand | bounded micro-choice |
| Todo JSON field order | schema; tests never depend on order | bounded micro-choice |

**Result:** no delegation laundering. One micro-choice is missing from the list, the module test's stdlib predicate (Finding 2).

## Content-check substance at Phase 1 (finding source)

| Check | Result on the on-disk SDD |
|---|---|
| `logic_not_prose` | pass: GFM decision tables (Request outcome table, Contract readings) and a bare-fenced pseudocode block |
| `acceptance_criteria_verifiable` | pass as far as can be judged by reading. The first heading containing "acceptance"/"criteria" is `## Acceptance criteria`; its scenarios are `- ` bullets with concrete given/when/then and pinned messages. No vague term in the bullets. (The checker source is not in the image, so the exact pattern list was not read.) |
| `no_vague_language` | at risk: three "may" (Finding 3) |
| `ceiling_realism` | not triggered: no ceiling keyword sits within 40 runes of a number with a unit (the only ceiling words, "no request-size cap" and "no limit", carry no number) |
| `data_model_has_ddl` | pass: explicit "No schema change: there is no database, no DDL" |
| `operational_design_present` | pass: the E1 escape `NONE - NO RUNTIME SURFACE:` with a real reason, and no flywheel content beside it |
| `signoff_present` | not required: no Accepted runtime record on this tenant is indicated, and the SDD carries none |
| `pre_merge_acts_placed` | pass: `**Deployables:** none`; no Story owns terraform/, cmd/, .tf or a workflow path; no post-merge Story |
| `criteria_allocated` | expected red at Phase 1. The section lists each Feature criterion and ST-1 to ST-5 with 2 to 4 scenarios, each with at least one negative. The coverage mapping for fc-8e8ed9eef694 is incomplete (Finding 1) |
| `test_plan_meets_bar` | pass by reading: one `test-plan` block with the `# test-plan:v1` marker; the component minimum is met (12 component rows); every Feature criterion is named by a `feature` row; layers match their meanings (store tests are unit, `NewRouter` tests are component, the go.mod/import check is contract). The observation row is grammatical, but its producer cannot observe the fact (Finding 1) |
| `acceptance_runners_named` | not triggered: no e2e, performance or eval row |
| `deployables_declared` | pass: exactly `**Deployables:** none` on a client tenant with no deployed artifact |
| clause-block checks | self-vacate: this is not a clause-block pilot (no clause block, no `review_items`), so there is no `## Clause review` section |

## Simulated-builder checks

- **Work packages:** 2 Stories, within the ceiling of 5.
- **Pre-merge deliverables:** every deliverable is Go source or a test under `internal/api`. Nothing depends on Terraform, a release, or a person's push.
- **One landing per Story:** both Stories are built in one lane and merged in one PR. No second landing and no held part.
- **Post-merge observations:** there is no post-merge Story. The one post-merge fact the criteria need has no machine producer (UD-1).
- **Frozen packages:** `buildguard/testdata/package_budget.tsv` is absent from the checkout, so no package is frozen.
- **Seam claims:** the `seam-claims` block declares no seam, consistent with a single-Feature Epic. The cross-Story store seam is pinned in Go in §Data model.
- **Register bindings (Designer's point 3):** `NONE - NO REGISTER BINDINGS` is correct. `query_register(kind: packet, responsibility_id: todo-crud-endpoints)` returns 0 rows.
- **Existing regression tests:** the rows `TestHealthReturnsOK` and `TestUnknownRouteReturns404` name tests that already exist in `internal/api/router_test.go`. The SDD states that no lane edits them, and the unchanged check is a Phase G `git diff`, per the test-plan grammar's rule for an "unchanged" negative.
- **Operational design:** the escape is valid and its reason is a real absence of runtime surface.
- **Sprawl:** the client summary partly restates §Contract readings, but within normal bounds. No altitude violation: the implementation is stated as constraints, and the store's Go surface is pinned only because it is a cross-Story seam.

## Re-review round 1

**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit cef1a88. This is a buildability-mandate re-run, so the whole document was re-read. The revision diff `6bf512e..cef1a88` and each finding's locus were checked against it.
**Verdict:** ACCEPTABLE

### Verdict

ACCEPTABLE. Read again as the builder, nothing needs asking. Every status, message and order is pinned in the request outcome table and pseudocode, and the C-8 ordering maps onto one `json.Unmarshal` call plus `errors.As`, which was confirmed by measurement. The store seam is pinned in Go, and each clause of fc-8e8ed9eef694 now has a producer that can observe it when it is read. The unresolved-decisions register is empty. One new low finding concerns the evidence source of the post-merge observation row. It is non-blocking under the severity floor.

### Findings answered this round

| Finding | Status | Evidence |
|---|---|---|
| Finding-fc-8e8ed9eef694-merge-6C15 | FIXED | The old row is split. `obs/todo-crud-endpoints/go-gate-green-on-pr-head` (producer `verifier`, before merge, forge check run on the PR head) and `obs/todo-crud-endpoints/merged-to-main-by-builder` (producer `acceptance_lane`, after merge, conductor close-out record) replace it. The placement clause is backed by I-9 plus the Phase G check that every changed `.go` path is under `internal/api/`. The coverage table and the paragraph under it, the summary honesty point, §Assumptions and risks and §Operational design all agree on producer and timing. |
| Finding-module-test-import-QVXN | FIXED | There is now one predicate everywhere: I-9, fc-8e8ed9eef694 S3/S4, ST-5 and ST-5 S3, and the `TestModuleUsesStandardLibraryOnly` asserts all say the first path element contains no `.`, which admits no module-internal path. The parsing technique is delegated, bounded by I-9, non-test files of `internal/api` only, no `go.mod` read and no `go` command. |
| Finding-no-vague-language-K1VY | FIXED | `grep -w -i may` finds 0 hits. The three sentences now read "is allowed to bypass" (summary and §Assumptions and risks) and "`list` is allowed to cost time linear". The only remaining hedge word is "could not" in the summary's required heading "What we checked, and what we could not". |
| Finding-stdlib-only-module-05X8 (B) | FIXED | The `go.mod` no-require assertion is dropped. The test reads only non-test files of `internal/api`, and the SDD states it is trial-scoped and stays green when a later Feature adds a dependency elsewhere. The `go.mod` invariance moved to a Phase G diff check. |
| Finding-c-2-case-5BN6 (B) | FIXED | C-2 uses the `encoding/json` default key matching, and the decoder is a `*string`/`*bool` struct after a non-object pre-check. The bespoke-decoder delegation is gone. |
| Finding-c-1-reading-NXG5 (B) | FIXED | See the skeptic review. C-1 is consistent across C-1, U8, the store rule, I-6, ST-1, fc-f1239a3c5408 S2, both test rows, §Assumptions and risks, the summary and the PATCH Contract. |
| Finding-client-summary-omits-ZSCD (B) | FIXED | C-7, the pinned error wording, "expected to merge" with record-based confirmation, and the ec-bfdda7f9a2f6 trace are all present. |

### New material checked

- **Rows C-8, P3–P6, U4–U6.** Buildable as written. The delegated decision "`errors.As` to `*json.UnmarshalTypeError` and its `Field`" yields exactly `"title"` or `"completed"`, for any key casing. The test row `TestCreateTodoRejectsInvalidBodies` covers "both wrong-typed in either order". The C-8 rationale misstatement is Finding-c-8-rationale-T1QW (low, skeptic lens).
- **Observation row `merged-to-main-by-builder`.** Its timing is valid: the fact exists at the acceptance read, and no person confirms it. Per `references/test-plan-section.md`, a bare `acceptance_lane` row is unbound only for a runtime fact. This is a machine-written record that the acceptance lane reads, so the SDD's binding argument holds. New: Finding-merged-main-by-XGSV (low). The SDD does not show that the close-out record names the merging identity. The forge PR record's merged-by is a sure fallback, and widening the `evidence` line to it closes the gap.
- **Placement via I-9.** Mechanically checkable. `TestModuleUsesStandardLibraryOnly` enforces the import predicate, and Phase G enforces the path set. Together they discharge "store and handlers in internal/api".

### Whole-document buildability checks (re-run)

- **Work packages:** 2 Stories, under the ceiling of 5. Each lands whole in one PR, and nothing is post-apply or person-only.
- **Post-merge observations:** there is no post-merge Story. The single post-merge fact is read by `acceptance_lane` from a machine record, and no `person` reading is declared.
- **Frozen packages:** `buildguard/testdata/package_budget.tsv` is absent, so none applies.
- **Delegated decisions:** 13 entries, each a bounded micro-choice. New: type-error-to-member mapping (bounded by P3/P4/U4/U5 and C-8) and module-test parsing (bounded by I-9). No delegation laundering.
- **Content checks:** `no_vague_language` now passes by grep. `criteria_allocated`: each Feature criterion and ST-1 to ST-5 has 2 to 4 scenarios with at least one negative, and fc-8e8ed9eef694 is fully mapped. `test_plan_meets_bar`: 12 component rows, every Feature criterion is named by a feature row, and both observation rows are grammatical. All other checks are unchanged from round 1 and pass.
- **Sprawl:** the summary's judgment calls restate C-1 to C-8 in plain words, which is acceptable for a client summary. No altitude violation.
- **Minor wording (no finding):** the summary's judgment call says an update "whose fields are all empty values". This means null; an empty-string title is 400 per U6. The pinned rows are unambiguous.

### Findings (this lens, current)

| Finding | Severity | Status |
|---|---|---|
| Finding-fc-8e8ed9eef694-merge-6C15 | medium | FIXED (for the lane to resolve) |
| Finding-module-test-import-QVXN | low | FIXED |
| Finding-no-vague-language-K1VY | low | FIXED |
| Finding-merged-main-by-XGSV | low | NEW, open |

Unresolved-decisions register: `NONE - NO UNRESOLVED DECISIONS` (see `## Unresolved decisions`).

## Re-review round 2

**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit c83a328. Revision diff `991e319..c83a328`: the Phase 5 transcription of the minted Story criterion ids, the revision-2 acceptance scenarios, and the round-2 fixes. This is a buildability-mandate re-run, so the whole document was re-read. Graph criterion fc-8e8ed9eef694 was read at revision 3.
**Verdict:** NEEDS_WORK

### Verdict

NEEDS_WORK. Read as the builder, both Stories are still buildable without asking. The id transcription is complete and consistent, and every criterion has exactly one well-formed negative scenario. One acceptance clause is the exception. Round 2 cleared the server check `observation_unbound at tests[18]` by re-binding `obs/todo-crud-endpoints/merged-to-main-by-builder` to `producer: integration_verify`, but for this Epic that producer records nothing. That leaves the "merges to main by Builder" clause of fc-8e8ed9eef694 without a lane that can record it, which is UD-1 (Finding-merged-main-by-RSJC, medium).

### Findings answered this round

| Finding | Status | Evidence |
|---|---|---|
| Finding-merged-main-by-XGSV (mine) | FIXED | The row's `evidence` now reads "the forge's merged pull-request record of the Feature's pull request on main (merge commit on main, merged-by identity), corroborated by the graph fact of the conductor close-out record". The source now certainly carries the merging identity. The producer change made alongside it raises the new finding below. |
| Finding-c-8-rationale-T1QW (A, skeptic) | FIXED | See the skeptic review. C-8's Why now says a wrong-typed member "decodes to a non-nil zero value (`{"title":5}` gives `Title` = `""`)". |
| Finding-client-summary-says-355R (B, note only) | FIXED | The summary's Decisions line no longer says "contradicts nothing". It names the two `{}` sentences that pull against each other and the C-1 reading. |
| Server check `test_plan_meets_bar` `observation_unbound at tests[18]` | Grammar cleared; substance NOT FIXED | Judged against test-plan-section.md §4 "Where a runtime fact binds": "Naming the producer does not bind the row to anything it can observe". The binding paragraph claims "the Epic's integration verification runs after the Epic's member Features land and reads main". The SDD does not check that claim, and two facts contradict it. First, §Cross-Feature seams says "Single-Feature Epic", and `bld-integration-verify/SKILL.md` Step 1 says "Single-member Outcome (T1): no-op. Record `single_member_no_joint`. Mint nothing." Second, neither mode of that skill records a Feature's test-plan observation rows. None of the four binding shapes in §4 applies. The closest is the fourth: a forge or governance record is "not a row of this plan", and the criterion is reworded or moved to its owner. Filed as Finding-merged-main-by-RSJC (medium, UD-1). |

### New finding

- **Finding-merged-main-by-RSJC (medium, new).** The row is bound to a producer that will not produce it, so the acceptance lane would judge the clause unverified and defer it. That deferral is a decision-authority ask, which is an intervention against the no-human-intervention clause of Epic exit ec-bfdda7f9a2f6. In the same area, fc-8e8ed9eef694 S2 (on disk and at graph revision 3) still says "the acceptance lane reads the conductor close-out record ... then the record shows the merge to main performed by Builder's identity". The binding paragraph says instead that the acceptance lane reads the `integration_verify` record. Required cure: either (a) drop the row and propose a criterion change that moves the merge clause to the trial's own evidence (the PDR Compliance section names "the merged PR, the Go Gate run"), or (b) cite a shipped procedure that records this observation after merge, then align S2 with it. (Registration note: the Finding's `authored_at_commit` was mistyped at registration. The correct sha, c83a32866825b226c296b881200e046767b45c62, is recorded in a Comment on the Finding, because the property is reserved.)

### Acceptance-scenario check (revision 2)

All 12 criteria have exactly one `negative: true` scenario: fc-089ed27aeddb S4, fc-a1acaeb7f25f S3, fc-0b44a5cc5239 S3, fc-f1239a3c5408 S4, fc-35a46d6ae709 S3, fc-4de53ee3d606 S3, fc-8e8ed9eef694 S4, st-0022d0091b9f S4, st-3fb56cf54449 S2, st-baa580e49774 S4, st-d909e0c823c0 S4 and st-f789b50d73ae S4. Each negative `then` names the forbidden event as something that happens, for example "a todo is stored and the response is 201", "the response body is null", "the new todo is issued the reused id \"2\"", "the response is 400 instead of 404" and "a Go file outside internal/api or a non-standard-library import is present". None is phrased as a refusal. The positive scenarios carry the 400/404 refusals as `negative: false`, which agrees with the outcome table. fc-8e8ed9eef694 scenarios on disk match graph revision 3 word for word. The defect in that criterion is in S2, which is a positive scenario (covered by the new finding above).

### Transcription check

ST-1 to ST-5 map one-to-one onto st-0022d0091b9f, st-3fb56cf54449, st-baa580e49774, st-d909e0c823c0 and st-f789b50d73ae in all four places: the Stories table, the Story-criteria list, the coverage table and every test-plan `verifies` list. No `ST-n` local key remains anywhere in the SDD. Every Story criterion is named by at least one feature-scoped test row.

### Whole-document buildability checks (re-run)

- **Work packages:** 2 Stories, within the ceiling. Each lands whole in one PR, and none owns a post-apply or person-only act.
- **Frozen packages:** none, because `buildguard/testdata/package_budget.tsv` is absent.
- **Delegated decisions:** 13 entries, unchanged since round 1. Each is a bounded micro-choice, with no delegation laundering.
- **Operational design:** the escape still has a real reason (nothing is deployed). Its text now names the Epic integration verification as the after-merge reader, which inherits UD-1.
- **Content checks:** `no_vague_language` passes (`grep -w -i may` finds 0 hits). `criteria_allocated` passes, with 2 to 4 scenarios per criterion and exactly one negative each. `test_plan_meets_bar` grammar now passes, with 12 component rows and every criterion named by a feature row. Its binding substance is UD-1.
- **Sprawl:** the round-2 additions are proportionate. No altitude violation.

### Findings (this lens, current)

| Finding | Severity | Status |
|---|---|---|
| Finding-merged-main-by-XGSV | low | FIXED (for the lane to resolve) |
| Finding-merged-main-by-RSJC | medium | NEW, open (UD-1) |

The unresolved-decisions register has one row, UD-1 (see `## Unresolved decisions`).


## Enactment check (keep-wording, 9c58b2b1)

Scope: `git diff e843c7e a7d1431`, the DA-directed enactment edits only (M7KX Amendment 15; no converge round consumed). Verdict: CLEAN.

- The test-plan block changed only by deleting the `obs/todo-crud-endpoints/merged-to-main-by-builder` row; 18 rows remain (+1 observation row), and the handoff's count and block sha256 match.
- The summary honesty point, the coverage paragraph, the binding paragraphs of §Test plan, the Operational design escape, §Assumptions and risks and the handoff all agree: the Go Gate clause rides the verifier observation row; the merge clause has no plan row and is judged at acceptance from the merged pull request and the conductor close-out record, carried by ec-bfdda7f9a2f6. No text still names a merged-to-main row or an integration-verification producer.
- S2 of fc-8e8ed9eef694 (acceptance reads the conductor close-out record) agrees with the new text.
- No new unresolved decision. The register reads NONE.
