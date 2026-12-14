# Skeptic review: todo-crud-endpoints

**Reviewer:** Reviewer A (skeptic lens, with the operability mandate)
**SDD under review:** `docs/sdd/todo-crud-endpoints-sdd.md` at commit 6bf512e (whole document, first round)
**Governing record:** PDR-todo-crud-endpoint-WNE0 (Endpoint Contract binding and fixed)
**Brief:** `docs/briefs/todo-brief.md`
**Verdict:** NEEDS_WORK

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
