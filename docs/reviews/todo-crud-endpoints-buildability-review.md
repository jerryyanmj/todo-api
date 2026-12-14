# Buildability / completeness review: todo-crud-endpoints

**Reviewer:** Reviewer A (buildability lens, simulated-builder mandate)
**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit 6bf512e (whole document, first round)
**Governing record:** PDR-todo-crud-endpoint-WNE0
**Brief:** `docs/briefs/todo-brief.md`
**Verdict:** NEEDS_WORK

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

<!-- ud-register:v1 -->

| UD | Finding | Decision | SDD locus |
|---|---|---|---|
| UD-1 | Finding-fc-8e8ed9eef694-merge-6C15 | How the "merges to main by Builder with Go Gate green" and "store and handlers in internal/api" clauses of fc-8e8ed9eef694 are discharged: the named verifier producer runs before the merge, and no post-merge producer, signal or placement check exists | §Test plan |

**Considered and not registered as a UD:**
- **C-1, PATCH `{}` and `updated_at`.** The SDD pins the choice in rows C-1 and U8, the store's all-nil rule and scenario S2. A builder can build it without asking. The open item is the owner's ratification of a reading of a self-contradictory fixed contract, and that happens at the PDR's design-approval point. It is tracked as Finding-c-1-reading-NXG5 (strategic) and Finding-c-1-reading-GCHR (skeptic, linked `duplicate_of`).
- **C-2 to C-7.** Each is a pinned reading with a stated basis. None widens validation beyond the Endpoint Contract (see the skeptic review's table).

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
