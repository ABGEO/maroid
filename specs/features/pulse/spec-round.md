---
id: PULSE
title: The check-ins of a person, the round on Telegram
type: spec
status: approved
created: 2026-11-23
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [TG, TGMSG]
requirements: features/pulse/requirements-round.md
---

# Specification: The round on Telegram

`spec.md` holds the design. This file holds the states of a round, its messages, the
handling of a press and a reply, and the change of an answer. Every message goes
through `message.Messenger` (`TGMSG`). [`spec-round-scenarios.md`](spec-round-scenarios.md)
holds the scenarios of the closing message and of a change.

## 4.4 Flow

### The states

```mermaid
stateDiagram-v2
    [*] --> offered: tick fires
    offered --> started: Start
    offered --> declined: Decline
    started --> done: last prompt answered or skipped
    offered --> expired: next round, turn-off
    started --> expired: next round, turn-off
```

```mermaid
stateDiagram-v2
    [*] --> pending
    pending --> waiting: its turn
    waiting --> answered: an answer
    waiting --> skipped: Skip
    waiting --> expired: expiry
    pending --> expired: expiry
    answered --> changing: Change
    skipped --> changing: Change
    changing --> answered: an answer, or Keep or expiry with a value
    changing --> skipped: Skip, or Keep or expiry with no value
```

One prompt of a round waits at a time, and at most one changes (`PULSE-DD-041`). A
changing prompt holds its old value until its answer, Skip, or Keep settles it.

### The messages

| Moment           | Text                                                   | Markup                                            | Realizes       |
| ---------------- | ------------------------------------------------------ | ------------------------------------------------- | -------------- |
| Start prompt     | `Evening check-in, 10 questions.`                      | Start `start`, Decline `decline`                  | `PULSE-FR-011` |
| Started          | `Evening check-in, 10 questions. Started.`             | none                                              | `PULSE-FR-013` |
| Declined         | `Evening check-in: declined.`                          | none                                              | `PULSE-FR-012` |
| Done             | `Evening check-in: done.`                              | none                                              | `PULSE-FR-082` |
| Closing          | `Evening check-in done. 9 answers stored, 3 skipped.`  | none                                              | `PULSE-FR-083` |
| Expired          | `Evening check-in: expired.`                           | none                                              | `PULSE-FR-010` |
| Scale            | `How is your mood? (1 bad, 5 great)`                   | one row `v:1` to `v:5`, then Skip `skip`          | `PULSE-FR-017` |
| Yes or no        | `Did you exercise today?`                              | Yes `y`, No `n`, then Skip                        | `PULSE-FR-017` |
| Choice           | `What did you drink?`                                  | two choices a row, `c:<choice id>`, then Skip     | `PULSE-FR-017` |
| Number           | `Weight (kg)`                                          | quick values `v:<n>`, then Skip, a claim          | `PULSE-FR-018` |
| Text             | `The main thing today?`                                | Skip, a claim                                     | `PULSE-FR-019` |
| Location         | `Where are you?`                                       | keyboard: Send location, Skip; a claim            | `PULSE-FR-020` |
| Answered         | `How is your mood? 4`, `Weight (kg) 72.5`              | Change `change`                                   | `PULSE-FR-089` |
| Skipped          | `How is your mood? skipped`                            | Change `change`                                   | `PULSE-FR-016` |
| Reopened         | the text of the question                               | the markup of its type, then Skip and Keep `keep` | `PULSE-FR-085` |
| Asked again      | `Weight (kg) asked again below.`                       | none                                              | `PULSE-FR-085` |
| Change open      | `Finish the change first.`                             | the answer of the press                           | `PULSE-FR-087` |
| Retry, change    | `Answer the question you are changing, or press Keep.` | none                                              | `PULSE-FR-087` |
| Expired question | `How is your mood? expired`                            | none                                              | `PULSE-FR-010` |
| Retry, number    | `Send a number from 30 to 250, or press Skip.`         | none                                              | `PULSE-FR-018` |
| Retry, text      | `Send at most 1000 characters, or press Skip.`         | none                                              | `PULSE-FR-019` |
| Retry, location  | `Share a location, or press Skip.`                     | none                                              | `PULSE-FR-020` |
| After a location | `Location saved.` or `Skipped.`                        | remove the keyboard                               | `PULSE-FR-020` |
| Location expired | `The location question expired.`                       | remove the keyboard                               | `PULSE-FR-010` |
| Closed, a notice | `This check-in is closed.`                             | the answer of the press                           | `PULSE-FR-088` |

In a round of two or more questions, the text of each question row starts with
`<position>/<count>: `, from the asked text to `Expired question`: `1/6: How is your
mood? 4`, `2/6: Weight (kg) asked again below.` (`PULSE-FR-090`, `PULSE-DD-047`). A
round of one question shows the text alone. The start prompt, the closing message,
the notices, and the retries carry no position.

A check-in with one question reads `1 question`. A scale with no label shows no
parentheses. A number shows its unit in parentheses. A scale of more than 5 values
takes two rows. A number prints with no trailing zero, `72.5`, `8`.

The closing message counts the values of the round and its skipped prompts. No value
reads `No answer stored`, one reads `1 answer stored`, and a count of 0 skipped drops
`, 0 skipped`: `Midday check-in done. 1 answer stored.`

A reopened location question shows the keyboard Send location, Skip, and Keep. Any
other reopened question shows inline buttons, with Keep `keep` beside Skip.

### A press

`telegram.Receiver.OnTelegramPress(ctx, press)` finds the round by
`start_message_id` or the prompt by `message_id`. No row: the notice
`This check-in is closed.` (`PULSE-FR-088`).

- `start` on an offered round: the round becomes started, the first prompt waiting.
  Edit the start prompt to "Started", then send the first question.
- `decline` on an offered round: the round becomes declined. Edit the start prompt.
- `v:<n>`, `y`, `n`, `c:<choice id>`, or `skip` on a waiting prompt of a started round,
  with no changing prompt in it: in one transaction, the prompt becomes answered or
  skipped, an answer inserts its value, and the next pending prompt becomes waiting,
  or the round becomes done. After the commit: edit the question to its answer with
  Change, release its claim, then send the next question, or edit the start prompt
  to "done" and send the closing message.
- The same press while the round holds a changing prompt: the notice
  `Finish the change first.`, and nothing changes.
- `change` on an answered or skipped prompt of a started round with no changing
  prompt: the prompt becomes changing. A scale, a yes or no, or a choice edits its
  message to the question with its markup, Skip, and Keep. A number, a text, or a
  location edits its message to `<title> asked again below.` and sends the question
  again with Keep and a claim. The prompt keeps the message of the new question.
- `change` while another prompt of the round changes: the notice `Finish the change
first.`
- An answer or `skip` on a changing prompt: in one transaction, the old value goes, an
  answer inserts its value with `answered_at` now (`PULSE-DD-042`), and the prompt
  becomes answered or skipped. The waiting prompt stays as it is. After the commit:
  edit the question to its answer with Change, and release its claim.
- `keep` on a changing prompt: the prompt becomes answered when it holds a value,
  else skipped. Edit the question to its old answer with Change, and release its
  claim.
- Anything else: the notice `This check-in is closed.`

A location question that settles sends `Location saved.` or `Skipped.` When the
waiting prompt is a location question too, that message carries the keyboard of the
waiting prompt instead of the removal (`PULSE-DD-045`). The closing message
follows it.

Each change of state is one `UPDATE ... WHERE state = <expected> RETURNING`. No row
returned means another press or a tick won, and the press gets the closed notice
(`PULSE-DD-009`).

### A reply

`OnTelegramReply(ctx, reply)` finds the prompt by `reply.Message`. It parses by type:

| Type     | Accepts                                                                          | Else                   |
| -------- | -------------------------------------------------------------------------------- | ---------------------- |
| number   | `^-?[0-9]+([.,][0-9]+)?$`, from `config.min` to `config.max`, at most 6 decimals | retry, the claim stays |
| text     | 1 to 1000 characters after trim. "Skip" is a text here.                          | retry, the claim stays |
| location | `reply.Location`, or the text `Skip` from the keyboard                           | retry, the claim stays |

An accepted reply runs the step of a press with that value. When the round of the
prompt holds a changing prompt, the reply answers the changing prompt and parses by
its type, whichever claim it reached (`PULSE-DD-044`). A reply that the changing
prompt cannot take sends `Answer the question you are changing, or press Keep.` A
reply on a prompt that neither waits nor changes releases the claim and gets no
message. The text `Keep` from the keyboard of a reopened location runs `keep`.

### The expiry

`round.Service.Expire(ctx, rounds)` runs after the commit that marked the rounds
expired. The same transaction settles a changing prompt to answered or skipped, by
its value, and the value stays. For each round it edits the start prompt to
"expired". For each prompt that waited it edits the question to "expired" and
releases the claim. A prompt that changed edits its question to its old answer, with
no button, and releases its claim. A location prompt
that waited sends `The location question expired.` to remove the keyboard. A changing
location prompt sends it when no location prompt waited. A failure
of an edit or a release is logged with the round, and the expiry goes on.

### The claim

A number, text, or location question sends with `ClaimReplyUntil` of now plus 29
days, inside `message.Lifetime`. A reopened number, text, or location question
claims the same way. An answer, a skip, a Keep, and an expiry release it. A round
that never expires keeps its question for 29 days at most.

## 5. Design decisions

### `PULSE-DD-008`

**Realizes:** `PULSE-FR-011` to `PULSE-FR-013`, `PULSE-FR-016`, `PULSE-FR-017`,
`PULSE-FR-084`, `PULSE-FR-085`
**Decision:** A round keeps `message.ID` of its start prompt, and a prompt keeps the
one of its question. A button value names only the action: `start`, `decline`,
`skip`, `y`, `n`, `v:<n>`, `c:<choice id>`, `change`, `keep`.
**Rationale:** `TGMSG` gives the press with its `message.ID`, so the row comes from a
unique index. The longest value, `c:<choice id>`, holds 38 of the 64 bytes, and a forged
value reaches only a row of the acting user.
**Alternatives:** The prompt identifier in each value: a choice then needs 76 bytes,
over the limit of 64.

### `PULSE-DD-009`

**Realizes:** `PULSE-FR-088`, `PULSE-INV-002`
**Decision:** Each step is a conditional update on the expected state, in the
transaction that inserts the value. The unique key on `prompt_id` backs it.
**Rationale:** A double tap and a tick that expires the round race. The first update
wins, and the second press reads the closed notice.
**Alternatives:** A lock on the round: the same result with a longer hold.

### `PULSE-DD-010`

**Realizes:** `PULSE-FR-018` to `PULSE-FR-020`, `PULSE-FR-022`
**Decision:** Only a number, a text, or a location question claims a reply. A scale,
a yes or no, and a choice take a button alone.
**Rationale:** `TG-008` sends a plain message to the oldest open claim. A question
with buttons claims nothing, so a stray message of the person reaches the rest of the
bot.
**Alternatives:** Every question claims: "4" typed on a scale would count, and a
message for another plugin would answer a mood.

### `PULSE-DD-011`

**Realizes:** `PULSE-FR-020`
**Decision:** A location question shows a reply keyboard, and the answer, the skip,
and the expiry each send one short message that removes it.
**Rationale:** Telegram removes a reply keyboard only with a new message, and a
message holds one markup (`TGMSG-DD-001`), so the next question cannot carry the
removal and its buttons both.
**Alternatives:** A location question last in each check-in, with the removal on the
done edit: an edit cannot remove a reply keyboard.

### `PULSE-DD-047`

**Realizes:** `PULSE-FR-090`
**Decision:** A prompt reads the highest position of the prompts of its round with
each read, as `question_count`, and `round.Place{Position, Count}` builds the prefix
of each question text from it.
**Rationale:** A press, a reply, a change, and an expiry each hold the prompt, not
the round. A round stores its prompts when it fires and never adds one, so its
highest position is its count. A delete of a question with no value deletes its
prompts, and the count of the rows then falls below a later position, as `6/5`. The
highest position never does.
**Alternatives:** A read of the round on each path: three more reads, and a round
passed through change, keep, and settle. A column of the count on each prompt: a copy
of a count of rows.

### `PULSE-DD-048`

**Realizes:** `PULSE-FR-090`
**Decision:** A scenario quotes a question text without its position, except a
scenario that verifies `PULSE-FR-090`. Its test compares the text after the position.
**Rationale:** About 50 lines of the older scenarios quote a question text. The owner
chose this on 2026-11-29: those scenarios keep their wording, and the scenarios of
`PULSE-FR-090` check the prefix exactly.
**Alternatives:** The exact prefix in each quoted text: a large change of the
scenarios, and a position to work out in each one.

### `PULSE-DD-041`

**Realizes:** `PULSE-FR-084`, `PULSE-FR-087`
**Decision:** A prompt has the state `changing`. The partial unique index
`prompts_changing_idx` on `(user_id, round_id) WHERE state = 'changing'` holds at most
one for each round, and a step on a waiting prompt checks that the round holds none.
A step and a Change each lock the row of the round first, with `Round.Lock`.
**Rationale:** The state and the index make two parallel presses of Change race on
the database, as `PULSE-DD-009` does for an answer. Without the lock, a Change and
the last answer each pass their check in parallel, and the round ends with a
changing prompt. Keep reads the old state back
from the value: a prompt with a value was answered.
**Alternatives:** A column `changing_prompt_id` on `rounds`: a second row to keep in
step with the prompt. A flag in memory: lost on a restart of the hub.

### `PULSE-DD-042`

**Realizes:** `PULSE-FR-086`
**Decision:** A change deletes the old value and inserts a new one, in the
transaction that settles the prompt. The new value keeps `occurred_at` and the
`prompt_id`, and takes `answered_at` of the change.
**Rationale:** A lookup of a location never changes (`PULSE-INV-005`), and
`location_lookups_value_fkey` cascades on a delete. The new value takes a lookup of
its own point at the next run of the job. The unique key on `prompt_id` holds across
the delete and the insert.
**Alternatives:** An update in place: the place of the old point stays on the new
point, or the trigger of the lookup refuses the change.

### `PULSE-DD-043`

**Realizes:** `PULSE-FR-085`
**Decision:** A scale, a yes or no, and a choice reopen in place. A number, a text,
and a location ask again in a new message, and the old one reads `asked again
below`.
**Rationale:** `message.Messenger` claims a reply and shows a reply keyboard only on
`Send`. An edit in place keeps the question where the person pressed Change. The
owner chose this on 2026-11-29.
**Alternatives:** Every type in a new message: one behavior, and the question moves
away from the press. An edit that claims a reply: a change of the contract of the
hub.

### `PULSE-DD-044`

**Realizes:** `PULSE-FR-087`
**Decision:** A reply to any claimed prompt of a round with a changing prompt answers
the changing prompt.
**Rationale:** `TG-008` hands a plain message to the oldest open claim. A waiting
number question holds an older claim than the question that Change asked again, so
the reply reaches the waiting prompt first, and pulse moves it.
**Alternatives:** Release the claim of the waiting prompt for the change: the hub
offers no claim of a message that was already sent, so the waiting question loses
its claim for good.

### `PULSE-DD-045`

**Realizes:** `PULSE-FR-087`
**Decision:** The message after a location carries the keyboard of a waiting location
question instead of the removal. A location that ends the round sends `Location
saved.` with the removal, then the closing message.
**Rationale:** A reply keyboard belongs to the chat, not to a message. A removal
after a changed location takes away the keyboard of the waiting location question.
The owner chose two messages at the end over one on 2026-11-29: `PULSE-SC-024` keeps
its text, and the step that ends a round stays one path.
**Alternatives:** A removal after every location: the waiting location question
loses its Send location button.

### `PULSE-DD-046`

**Realizes:** `PULSE-FR-084`, `PULSE-FR-088`
**Decision:** The Change buttons stay on the questions after the round ends. A press
gets `This check-in is closed.`
**Rationale:** Removing them takes one edit for each question, 12 for "Evening". The
notice of `PULSE-FR-088` already answers the press. The owner chose this on
2026-11-29.
**Alternatives:** An edit of each question at the end of the round.

## 7. Build plan

| #   | Step                                                                                  | Realizes                                       | Done |
| --- | ------------------------------------------------------------------------------------- | ---------------------------------------------- | ---- |
| 1   | The migration `20261130100000_prompts_changing`, and the repository methods           | `PULSE-FR-084`, `PULSE-FR-087`                 | [x]  |
| 2   | Change on an answer and a skip, and the closing message                               | `PULSE-FR-082`, `PULSE-FR-083`, `PULSE-FR-089` | [x]  |
| 3   | Change, Keep, and a new answer in place, the notice of an open change                 | `PULSE-FR-084` to `PULSE-FR-088`               | [x]  |
| 4   | A number, a text, and a location asked again, the reply during a change, the keyboard | `PULSE-FR-085` to `PULSE-FR-087`               | [x]  |
| 5   | The expiry of a changing prompt                                                       | `PULSE-FR-087`                                 | [x]  |
| 6   | The `.so` with `GOWORK=off`, then `PULSE-SC-093` on Telegram                          | `PULSE-FR-082` to `PULSE-FR-089`               | [x]  |
| 7   | `question_count` on the prompt, `round.Place`, and the prefix of each question text   | `PULSE-FR-090`                                 | [x]  |
| 8   | The tests of the older scenarios compare the text after the position                  | `PULSE-FR-090`                                 | [x]  |
| 9   | The `.so` with `GOWORK=off`, then `PULSE-SC-099` on Telegram                          | `PULSE-FR-090`                                 | [ ]  |

The repository gains `Prompt.Reopen(ctx, id string) (*model.Prompt, error)`,
`Prompt.Settle(ctx, id string, to model.PromptState) (*model.Prompt, error)`,
`Prompt.Changing(ctx, roundID string) (*model.Prompt, error)`,
`Prompt.CountOf(ctx, roundID string) (answered, skipped int, err error)`,
`Value.DeleteOfPrompt(ctx, promptID string) error`, and
`Round.Lock(ctx, id string) error`. `Reopen`, `Settle`, and `Changing`
form the interface `PromptChangeRepository`. `model.Prompt` gains `QuestionCount`, and
every read of a prompt fills it. `model.PromptStateChanging` joins
the states, and `errs.ErrChangeOpen` answers `Finish the change first.`

## Retired identifiers

This file has no retired identifier.
