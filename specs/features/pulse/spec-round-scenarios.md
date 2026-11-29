---
id: PULSE
title: The check-ins of a person, the scenarios of the closing message and a change
type: spec
status: approved
created: 2026-11-29
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [TST]
requirements: features/pulse/requirements-round.md
---

# Specification: The scenarios of the closing message and a change

[`spec-round.md`](spec-round.md) holds the design that these scenarios verify.

## 6. Scenarios

The harness of `spec-scenarios.md` serves. "Morning" fires at 09:00 and Nina starts
it at 09:05, so `m1` is its start prompt and `m2` asks `mood`. Morning asks `mood`,
`sleep_hours`, `sleep_quality`, `bedtime`, `woke_naturally`, and `weight`, in that
order.

### `PULSE-SC-081`

**Verifies:** `PULSE-FR-016`, `PULSE-FR-082`, `PULSE-FR-083`
**Layer:** integration

**When** Nina presses Skip on each of the 6 questions of Morning.
**Then** each question reads `<prompt> skipped` with the button Change `change`, the
round is done, `m1` reads `Morning check-in: done.`, no value exists, and the last
send reads `Morning check-in done. No answer stored, 6 skipped.`

### `PULSE-SC-082`

**Verifies:** `PULSE-FR-083`
**Layer:** integration

**When** Nina answers the first 3 questions of Morning and skips the other 3. On
Midday she answers `mood`. On Evening she answers each of the 10 questions, the last
with a shared location.
**Then** Morning closes with `Morning check-in done. 3 answers stored, 3 skipped.`
Midday closes with `Midday check-in done. 1 answer stored.` Evening closes with
`Location saved.` with the removal of the keyboard, then `Evening check-in done. 10
answers stored.`

### `PULSE-SC-083`

**Verifies:** `PULSE-FR-083`
**Layer:** integration

**When** Nina declines Afternoon. She answers 4 questions of Evening, and the round of
the next morning expires it.
**Then** no send reads `check-in done.`

### `PULSE-SC-084`

**Verifies:** `PULSE-FR-084`, `PULSE-FR-089`
**Layer:** integration

**When** Nina presses 4 on `m2`, then Skip on `m3`.
**Then** `m2` reads `How is your mood? 4` with one button, Change `change`. `m3` asks
`How many hours did you sleep? (h)`, then reads `How many hours did you sleep? (h)
skipped` with Change. `m4` asks `sleep_quality`.

### `PULSE-SC-085`

**Verifies:** `PULSE-FR-085`, `PULSE-FR-086`
**Layer:** integration

**Given** Nina answered 4 on `m2` at 09:10, and `sleep_hours` waits as `m3`.
**When** Nina presses Change on `m2` at 09:20, then 3.
**Then** after Change, `m2` asks `How is your mood? (1 bad, 5 great)` with `v:1` to
`v:5`, then Skip and Keep `keep`, and the prompt is changing. After 3, `m2` reads
`How is your mood? 3` with Change, and the prompt is answered. One `mood` value
holds 3, `occurred_at` 09:00, and `answered_at` 09:20. `m3` still waits, and the fake
records no new send.

### `PULSE-SC-086`

**Verifies:** `PULSE-FR-085`
**Layer:** integration

**Given** Nina answered 4 on `m2` at 09:10, and skipped `m3`.
**When** Nina presses Change on `m2`, then Keep. She presses Change on `m3`, then
Keep.
**Then** `m2` reads `How is your mood? 4` with Change, its prompt is answered, and
its value keeps its `id` and `answered_at` 09:10. `m3` reads `How many hours did you
sleep? (h) asked again below.`, and `m5`, the question asked again, reads `How many
hours did you sleep? (h) skipped` with Change. Its prompt is skipped.

### `PULSE-SC-087`

**Verifies:** `PULSE-FR-086`
**Layer:** integration

**Given** Nina answered 4 on `m2`, and `m3` waits.
**When** Nina presses Change on `m2`, then Skip. She presses Change on `m2` again,
then 5.
**Then** after Skip, no `mood` value exists, and `m2` reads `How is your mood?
skipped` with Change. After 5, one `mood` value holds 5, and the prompt is answered.

### `PULSE-SC-088`

**Verifies:** `PULSE-FR-085`, `PULSE-FR-086`, `PULSE-FR-087`
**Layer:** integration

**Given** Nina answered `sleep_hours` 8 on `m3`, and `weight` waits as `m7` with its
claim.
**When** Nina presses Change on `m3`. She sends "7" as a plain message, which reaches
the claim of `m7`. She then sends "72".
**Then** `m3` reads `How many hours did you sleep? (h) asked again below.` with no
button. `m8` asks `How many hours did you sleep? (h)` with its quick values, Skip,
Keep, and a claim. "7" records `sleep_hours` 7, `m8` reads `How many hours did you
sleep? (h) 7` with Change, and the claim of `m8` is released. `m7` still waits with
its claim, and `weight` holds no value. "72" records `weight` 72, and the round is
done.

### `PULSE-SC-089`

**Verifies:** `PULSE-FR-086`, `PULSE-FR-087`
**Layer:** integration

**Given** the check-in "Trip" asks `location`, then a second location question
`stay`. `location` holds home, 41.7151, 44.8271, with a recorded lookup. `m3` reads
`Location saved.`, and `stay` waits as `m4`, with the keyboard Send location and Skip.
**When** Nina presses Change on `m2` and shares the office, 41.7225, 44.7925.
**Then** `m2` reads `Where are you? asked again below.`, and `m5` asks `Where are
you?` with the keyboard Send location, Skip, and Keep. The share replaces the value:
the old value and its lookup are gone, and the new value holds the office with no
lookup. The message after it reads `Location saved.` with the keyboard Send location
and Skip of `stay`, not the removal. `stay` still waits.

### `PULSE-SC-090`

**Verifies:** `PULSE-FR-087`
**Layer:** integration

**Given** Nina answered `mood` and `sleep_hours`, and `sleep_quality` waits as `m4`.
**When** Nina presses Change on `m3`. She presses 4 on `m4`, then Change on `m2`. She
then sends "lots".
**Then** the press of 4 and the second Change each answer `Finish the change first.`
and record nothing. "lots" sends `Answer the question you are changing, or press
Keep.`, and the claim of the question asked again stays.

### `PULSE-SC-091`

**Verifies:** `PULSE-FR-087`
**Layer:** integration

**Given** Nina answered 4 on `m2`, and `sleep_hours` waits as `m3`.
**When** Nina presses Change on `m2`, and the round of Midday at 13:00 expires
Morning.
**Then** the `mood` prompt is answered, its value holds 4, and `m2` reads `How is
your mood? 4` with no button. `m3` reads `How many hours did you sleep? (h) expired`,
and its claim is released.

### `PULSE-SC-092`

**Verifies:** `PULSE-FR-084`, `PULSE-FR-088`, `PULSE-INV-002`
**Layer:** integration

**When** Nina presses Change on `m2` of a round that is done. On a started round with
two answers, she presses Change on `m2` and on `m3` in parallel.
**Then** the first press answers `This check-in is closed.`, and the value stays.
Of the pair, one prompt is changing, and the other press answers `Finish the change
first.`

### `PULSE-SC-094`

**Verifies:** `PULSE-FR-087`, `PULSE-FR-088`
**Layer:** integration

**Given** Nina answered the first 5 questions of Morning, and `weight` waits as `m7`.
**When** she presses Change on `m2` while she sends "72" on `m7`.
**Then** either the change opens and "72" gets `Answer the question you are changing,
or press Keep.`, or the round is done and Change answers `This check-in is closed.`
A round that is done holds no changing prompt.

### `PULSE-SC-093`

**Verifies:** `PULSE-FR-082` to `PULSE-FR-089`
**Layer:** manual

**Given** the compose stack with the new `pulse.so`, and an Evening round started on
Telegram.
**When** the owner answers Evening on a phone.
**Then** the owner checks each step:

1. Each answer shows Change, and the next question follows.
2. Change on `mood` reopens it in place, and 3 shows `How is your mood? 3`.
3. Change on `alcohol_drinks` asks it again at the bottom, and its old message reads
   `asked again below`. A typed number answers it, and the waiting question stays.
4. Keep on a reopened question shows the old answer.
5. The shared location ends the round with the closing message and no keyboard.
6. Change after the end answers `This check-in is closed.`
7. Data and History show the changed values.

### `PULSE-SC-095`

**Verifies:** `PULSE-FR-090`
**Layer:** integration

**When** Nina presses 4 on `m2`, Skip on `m3`, and Skip on the next 3 questions.
**Then** `m2` asks `1/6: How is your mood? (1 bad, 5 great)`, then reads `1/6: How is
your mood? 4`. `m3` reads `2/6: How many hours did you sleep? (h) skipped`. `m7` asks
`6/6: Weight (kg)`. The start prompt carries no position.

### `PULSE-SC-096`

**Verifies:** `PULSE-FR-085`, `PULSE-FR-090`
**Layer:** integration

**Given** Nina answered 4 on `m2` and 8 on `m3`, and `sleep_quality` waits as `m4`.
**When** Nina presses Change on `m2`, then Keep. She presses Change on `m3`, then 7.
**Then** `m2` asks `1/6: How is your mood? (1 bad, 5 great)` again, then reads `1/6:
How is your mood? 4`. `m3` reads `2/6: How many hours did you sleep? (h) asked again
below.` `m5` asks `2/6: How many hours did you sleep? (h)`, then reads `2/6: How many
hours did you sleep? (h) 7`.

### `PULSE-SC-097`

**Verifies:** `PULSE-FR-090`
**Layer:** integration

**When** Nina starts Midday and presses 4. She starts Morning of the next day, and
Midday of that day expires it.
**Then** the question of Midday asks `How is your mood? (1 bad, 5 great)`, then reads
`How is your mood? 4`, with no `1/1`. The first question of Morning reads `1/6: How is
your mood? expired`.

### `PULSE-SC-098`

**Verifies:** `PULSE-FR-090`
**Layer:** integration

**Given** Morning fired and Nina started it.
**When** Nina removes `bedtime` from Morning, then presses Skip on each question.
**Then** the last question asks `6/6: Weight (kg)`, and the next Morning holds 5
questions.

### `PULSE-SC-099`

**Verifies:** `PULSE-FR-090`
**Layer:** manual

**Given** the compose stack with the new `pulse.so`.
**When** the owner answers Morning and Midday on a phone.
**Then** each question of Morning starts with `1/6: ` to `6/6: `, before and after its
answer, and after a Change. The question of Midday shows no position.

## Retired identifiers

This file has no retired identifier.
