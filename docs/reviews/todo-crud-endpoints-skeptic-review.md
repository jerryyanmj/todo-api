# Skeptic review: todo-crud-endpoints

**Reviewer:** Reviewer A (skeptic lens, with the operability mandate)
**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit 6bf512e (whole document, first round)
**Governing record:** PDR-todo-crud-endpoint-WNE0 (Endpoint Contract binding and fixed)
**Brief:** `docs/briefs/todo-brief.md`
**Verdict:** NEEDS_WORK (round 1); ACCEPTABLE (round 1 re-review); current: NEEDS_WORK, see "Re-review round 2"

## Verdict

NEEDS_WORK. The design is tight, buildable and faithful to the Endpoint Contract in every row but one: the C-1 reading of `PATCH {}` asserts the negation of the final clause of the confirmed criterion fc-f1239a3c5408. The reading is defensible and disclosed, but it is the owner's call on a self-contradictory fixed contract, and nothing yet makes the acceptance verifier read the criterion the way the test does. One medium finding; it is a design-text fix plus an owner ruling at the design-approval point, not a re-author.

## Findings

| # | Finding | Severity | Title |
|---|---|---|---|
| 1 | Finding-c-1-reading-GCHR (linked `duplicate_of` Finding-c-1-reading-NXG5, filed by the strategic lens) | medium | C-1 reading of PATCH {} contradicts the literal last clause of confirmed criterion fc-f1239a3c5408 |

### 1. C-1 reading contradicts the literal criterion text (medium, contradiction)

**Evidence.**
- SDD §Contract readings, row C-1: "A PATCH with no present field (`{}`, all-null, or unknown fields only) changes nothing, `updated_at` included", basis "The empty-body rule is the specific case".
- SDD §Acceptance criteria, fc-f1239a3c5408 S2: "then the response is 200 with a body equal to the Todo before the request, `updated_at` included".
- Criterion fc-f1239a3c5408 (operator-authored, confirmed): "{} returns the todo unchanged ... and updated_at is set on every successful PATCH".
- PDR: "An empty body `{}` returns 200 with the todo unchanged. `updated_at` is set on every successful PATCH."

**Analysis.** A `{}` PATCH returns 200, so it is a successful PATCH; the two clauses cannot both hold literally. Judged on the Designer's flagged point (1): this is a real contradiction inside the fixed contract, not a gap the implementer may fill. The SDD's pinned reading is defensible but not stronger than the opposite one. "Every" is an explicit universal quantifier placed after the `{}` sentence, and "unchanged" can be read as covering only the user-editable fields. The "specific beats general" rationale does not settle which clause the owner meant. The PDR rejected leaving the contract to design, so a reading that picks one side of a conflicting clause needs the owner's ratification. The PDR's own approval point (approving the design) is the zero-intervention channel for that, and the client summary already surfaces it as judgment call #1. What is missing is the follow-through: the criterion text the verifier reads still says "every". Extending the rule to all-null and unknown-only bodies follows from "null is treated as absent" and "unknown fields are ignored", which make those bodies equivalent to `{}`. That extension is consistent and is not itself a finding.

**Recommendation.** Keep the reading, which is local and buildable. Restate C-1's basis as "the PDR's two clauses conflict for `{}`; design approval by the PDR owner is the ruling". At Phase 5 step 2a, file a `propose_criterion_change` on fc-f1239a3c5408, or have the owner record a reading, so the clause reads "updated_at is set on every successful PATCH that carries at least one present field". If the owner rules the other way, flip U8, the store's all-nil rule and S2, as §Assumptions and risks already describes. This is not an unresolved decision in the buildability register: the SDD decides it and a builder can build it. The open item is ratification at an approval point that already exists.

## Challenges checked and cleared (no finding)

Designer's flagged point (2): Contract readings C-2 to C-7, checked against the Excludes item "input validation beyond the rules in the Endpoint Contract".

| Row | Hostile reading tried | Result |
|---|---|---|
| C-2 case-sensitive keys | Does ignoring `"Title"` add validation? | No. JSON keys are case-sensitive, so `"Title"` is literally an unknown field, which the contract says is ignored. The reading removes a Go-library leniency and rejects nothing on its own account. POST `{"Title":"x"}` gets 400 only because `title` is then missing, a contract rule. |
| C-3 non-object body 400; trailing text malformed | Is `null`/`[]` → 400 extra validation? | No. For POST the outcome is 400 either way (title missing), and only the message differs. For PATCH, a body of the wrong JSON type falls under the contract's "a value of the wrong JSON type returns 400". Zero bytes and trailing text are not one valid JSON document, so they are "malformed JSON". The contract names the empty body literally as `{}`, so zero bytes is not `{}`. |
| C-4 `strings.TrimSpace` | "trimming spaces" read literally as U+0020 only would accept a title of tabs | A narrow literal reading is possible, but "trimming spaces" is the ordinary phrasing for whitespace trimming and the brief's Go idiom. Rejecting a tab-only title is the contract's non-empty rule applied, not a new rule. Accepted as a defensible pinned reading. |
| C-5 RFC3339Nano UTC | Is it valid RFC 3339? | Yes. RFC3339Nano output is valid RFC 3339. It is a representation choice, not validation. `time.Time.UTC()` also strips the monotonic reading, so equality in tests is sound. |
| C-6 exact string id match | Should `"01"` resolve to `"1"`? | No. The contract says "any id not in the store, numeric or not, returns 404", and only issued strings are keys. |
| C-7 POST wrong-type `completed` 400 | Is this validation the contract lacks for POST? | Borderline but defensible. A string cannot be stored as a boolean, so the only alternatives are silent coercion or silently dropping it, and each of those is also a rule the contract does not state. Go's own decoder would also refuse it. Same rule as PATCH, one decoder. No widening of accepted inputs. |

Other hostile readings, all cleared:
- **Router fallbacks R1/R2.** Checked empirically against Go 1.26 `net/http` with the five patterns. `GET /todos/` and `GET /todos/1/x` return 404 `text/plain`. `PUT /todos` returns 405 with `Allow: GET, HEAD, POST`. `POST /todos/1` returns 405 with `Allow: DELETE, GET, HEAD, PATCH`. HEAD on `GET /todos` is served by the GET handler. Rows R1, R2 and the HEAD note hold.
- **PATCH validate-then-apply.** `{"title":"x","completed":"yes"}` returns 400 and applies nothing, because the pseudocode validates every field before `store.update`.
- **404-before-400 under concurrency.** U1 then U7 covers a DELETE that wins between the existence check and the apply. `update` re-checks existence even for an all-nil patch (§Data model: it returns false when the id is absent).
- **Duplicate keys.** The last occurrence wins, which matches `encoding/json` into a map. This is consistent with any delegated decoding technique the bounding rows allow.
- **I-3/I-4 enforceability.** I-3 is enforced by `go test -race` in the Go Gate (ci.yml read in §Architecture verification). I-4 is a code-review constraint with no mechanical check. That is acceptable at leaf scope, because breaking it degrades latency, not correctness.
- **Error taxonomy.** In-memory operations cannot fail, so no handler writes 500. An encode failure after the header is sent is discarded, as `writeJSON` already does. Both are stated.

## Operability mandate

- **Failure modes and detection.** No runtime surface exists, because deployment is excluded by the PDR. The `NONE - NO RUNTIME SURFACE:` escape in §Operational design has a real reason. The one process-level failure mode, a merge that bypasses a red Go Gate, is declared, and its detection is assigned to the observation row. Whether that row's producer can actually see a post-merge fact is a buildability defect, filed by the buildability lens as Finding-fc-8e8ed9eef694-merge-6C15 and not duplicated here.
- **Numbers.** The only numbers are test workload parameters (50 goroutines × 20 creates = 1000 ids) and the contract's own ids. Neither is a capacity claim or a ceiling. Latency and throughput are carried as `unknown` in the brief and not invented in the SDD, which is correct.
- **Runtime dependencies.** Only the Go standard library, which is compiled in and has no down state.
- **Consumer semantics.** An empty list is `[]`, distinct from a failed call, which gets a status code and an Error body. A `{}` PATCH response cannot be told apart from a GET. That is the point of the C-1 reading, and it is part of Finding 1's ratification question. An absent `completed` means false at create and "unchanged" at PATCH, stated both times.

## Plausibility note

The SDD has 0 consumed events and 5 endpoints, so the plausibility clause does not bind. One finding is filed on this lens.

## Re-review round 1

**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit cef1a88 (revision diff `6bf512e..cef1a88`, each finding's locus, and the pinned surfaces: endpoint contract, request outcome table, contract readings, invariants, acceptance criteria; graph Contracts `contract-todo-crud-endpoints-post-todos` and `-patch-todo` re-read)
**Verdict:** ACCEPTABLE

### Verdict

ACCEPTABLE. The C-1 reading now follows the Team Lead's direction (every 200 PATCH sets `updated_at`) and is consistent across all pinned surfaces and both updated graph Contracts. The new row C-8 is achievable with `encoding/json` alone, which was checked by measurement, and it orders only messages among 400 responses, so it adds no validation beyond the PDR. One new low finding: C-8's stated reason misdescribes the library. The pinned order is still correct, and the finding is non-blocking under the severity floor.

### Findings answered this round

| Finding | Status | Evidence |
|---|---|---|
| Finding-c-1-reading-GCHR (mine) | FIXED | C-1 now reads "Every PATCH that returns 200 sets `updated_at` to the clock now, including `{}`, all-null and unknown-members-only bodies", with "unchanged" meaning `title`/`completed`. U8 (`updated_at` = clock now), the store's all-nil rule, I-6, ST-1, fc-f1239a3c5408 S2, `TestStoreUpdateTimestamps`, `TestPatchTodo`, §Assumptions and risks, the client summary and the PATCH Contract description ("Every 200 sets updated_at to now, including {} / all-null / unknown-only bodies") all agree. The criterion's "updated_at is set on every successful PATCH" now holds literally, so no criterion change is owed. The only residual "unchanged" wording is the OpenAPI `200: updated or unchanged`, which is compatible with that reading. |
| Finding-c-1-reading-NXG5 (B) | FIXED | Same evidence. The judgment call in §Summary for the client names the alternative and its one-row flip (C-1 and the rows that cite it). |
| Finding-c-2-case-5BN6 (B) | FIXED | C-2 now uses `encoding/json` default key matching into a `*string`/`*bool` struct. The `"Title"` judgment call, ST-3's old `{"Title": "x"}` scenario and the bespoke-decoder delegation are gone. |
| Finding-client-summary-omits-ZSCD (B) | FIXED | The summary adds C-7 ("done flag that is not true or false ... is refused"), the pinned error wording, "expected to merge with the CI check green" with record-based confirmation, and the ec-bfdda7f9a2f6 trace (summary and §Stories). C-6 is still not in the summary, and B's recommendation did not require it. |

### New material scrutinised

- **C-8 (type errors before presence; first wrong-typed member in body order decides).** Measured with `encoding/json` on the Go 1.26 toolchain (go.mod says 1.24, with the same semantics): `{"completed":"yes","title":5}` gives `UnmarshalTypeError.Field = "completed"`, and `{"title":5,"completed":"yes"}` gives `"title"`. `Field` is the JSON name even for key `"TITLE"`. Decoding continues after a type error, and the earliest error is the one returned. So "first wrong-typed member in body order" is exactly what one `json.Unmarshal` call plus `errors.As` yields, with no hand-rolled scanning. Not beyond the PDR: every C-8 outcome is a 400 the PDR already mandates (wrong type, missing title, empty title), and C-8 only chooses which message a doubly-wrong body gets. ST-3 S3 (`{"completed":"yes"}` gives `completed must be a boolean`) follows from P4 before P5.
- **C-8's Why is factually wrong (new, low): Finding-c-8-rationale-T1QW.** It says the decoder "leaves the other field nil". Measured: a wrong-typed member is set to a non-nil zero value (`{"title":5}` gives `Title = ""`, non-nil). The order is still right, and the real risk it guards against is the reverse: presence-first would misreport `{"title":5}` as `title must not be empty`. The pseudocode returns on the type error before reading `req.Title`, so builds that follow the pseudocode behave correctly. Only the rationale needs a one-line fix.
- **Reordered P3–P6 / U4–U6.** Checked each combination of type error, absence and emptiness against the pseudocode; the first matching row decides in every case. The PATCH validate-then-apply property still holds: `{"title":"x","completed":"yes"}` gives 400 and nothing is applied.
- **Duplicate keys (hostile reading).** With `{"title":5,"title":"x"}` the earliest type error is `title`, so the response is 400 `title must be a string` even though the final value is a string. This matches P3's "first wrong-typed member in body order". With `{"title":"x","title":null}` the last member wins and the field is nil, so the pseudocode reads it as absent. The table's "Present" wording ("holds a member ... with a non-null value") could be read the other way, but the pseudocode fixes outcomes, RFC 8259 discourages duplicate names, and the PDR is silent. No finding.
- **Observation row `merged-to-main-by-builder` (producer `acceptance_lane`).** The timing now works. The conductor writes the close-out at merge, and acceptance runs after it, reading an existing machine record. The SDD's argument that this is a record, not a runtime fact, is acceptable, and it is the cure I offered in round 1. The premise that the close-out record names the merging identity is not verified. The buildability lens files that as Finding-merged-main-by-XGSV (low).
- **Placement via I-9.** Sound. If no non-test file in `internal/api` imports a package whose first element contains `.`, then every handler and store `NewRouter` serves is declared in package `api`. Combined with the Phase G check that every changed `.go` path is under `internal/api/`, both placement readings are covered.

### Operability mandate (re-check)

Unchanged from round 1: no runtime surface, so the escape stands. The one process failure mode (a bypassed red Go Gate) is now detected before merge by the verifier row and confirmed after merge by the acceptance row. No new numbers or runtime dependencies were introduced. Consumer semantics: a `{}` PATCH now moves `updated_at`, so a client can tell a successful empty PATCH from a GET. That removes the round-1 indistinguishability point.

### Findings (this lens, current)

| Finding | Severity | Status |
|---|---|---|
| Finding-c-1-reading-GCHR | medium | FIXED (for the lane to resolve) |
| Finding-c-8-rationale-T1QW | low | NEW, open |

## Re-review round 2

**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit c83a328. Scope: revision diff `991e319..c83a328`, each finding's locus, and the pinned surfaces (contract readings, acceptance criteria, test plan). Graph criterion fc-8e8ed9eef694 was read at revision 3.
**Verdict:** NEEDS_WORK

### Verdict

NEEDS_WORK. The round-2 text fixes are correct. The hostile reading is of the test-plan re-bind. Changing `producer: acceptance_lane` to `producer: integration_verify` cleared the server's `observation_unbound` check by switching to a value the grammar accepts, not by binding the row to a lane that observes the fact. This Epic has a single Feature, and the shipped integration-verify skill no-ops on a single-member Outcome ("Mint nothing"), so the "merges to main by Builder" clause has no lane that will record it. The buildability lens files this as Finding-merged-main-by-RSJC (medium). It is not filed twice. On the skeptic side, the consequence is an operability gap: a failed or absent production of this observation looks to the acceptance lane like "no evidence" and is deferred to the decision authority. That deferral is a human intervention in a trial whose Epic exit forbids one.

### Findings answered this round

| Finding | Status | Evidence |
|---|---|---|
| Finding-c-8-rationale-T1QW (mine) | FIXED | C-8's Why now reads "`json.Unmarshal` reports only the earliest type error, and a wrong-typed member decodes to a non-nil zero value (`{"title":5}` gives `Title` = `""`), so checking type first keeps `{"title":5}` from being misreported as `title must not be empty`". This matches the measurement. The order and the pseudocode are unchanged. |
| Finding-merged-main-by-XGSV (A, buildability) | FIXED | The evidence now leads with the forge merged-PR record's merged-by identity. See the buildability review. |
| Finding-client-summary-says-355R (B, note only) | FIXED | The Decisions line now discloses the `{}` tension and contract reading C-1. "Contradicts nothing" is gone. |

### New material scrutinised

- **Re-bind to `integration_verify`.** This is the hostile reading above, filed as Finding-merged-main-by-RSJC. The SDD's own §Cross-Feature seams ("Single-Feature Epic") contradicts its binding paragraph's premise.
- **fc-8e8ed9eef694 S2 versus the re-bound row.** S2 still says the acceptance lane reads the conductor close-out record. The binding paragraph says the acceptance lane reads the integration-verify record. These are two different readers of two different records for one clause. This is folded into the same Finding, because the cure rewrites S2 anyway.
- **Revision-2 scenarios.** Every criterion has exactly one `negative: true` scenario, and each `then` states the forbidden event as happening. The negatives are faithful to the outcome table: st-d909e0c823c0 S4 "400 instead of 404" is the U1 inversion, and fc-35a46d6ae709 S3 "reused id \"2\"" is the I-1 inversion. No negative contradicts a pinned row.
- **Minted-id transcription.** The mapping is complete and one-to-one, and no `ST-n` local key remains.

### Operability mandate (re-check)

There is still no runtime surface. The one process failure mode, a bypassed red Go Gate, is detected before merge by the verifier row, which is bound and correct. Its confirmation after merge now depends on a producer that does not run for this Epic. Consumer-semantics question: what does an absent observation look like to the acceptance lane? It is indistinguishable from evidence that was never produced, so the lane defers the clause. That is a finding, and it is the one already filed (Finding-merged-main-by-RSJC).

### Findings (this lens, current)

| Finding | Severity | Status |
|---|---|---|
| Finding-c-8-rationale-T1QW | low | FIXED (for the lane to resolve) |
| Finding-merged-main-by-RSJC (buildability lens, cited) | medium | NEW, open |
