---
id: PULSE
title: The check-ins of a person, the round on Telegram
type: requirements
status: approved
created: 2026-11-23
updated: 2026-11-29
approved_by: Temuri
approved_on: 2026-11-29
constrained_by: [TG]
---

# Requirements: The round on Telegram

[`requirements.md`](requirements.md) holds the problem and the definitions.

## 5. Functional requirements

### `PULSE-FR-011`

A round must open with one start prompt. The start prompt must name the check-in and
the count of its questions, with the buttons Start and Decline.

**Examples:**

- Normal case: "Evening check-in, 10 questions." with Start and Decline.
- Limit case: a check-in whose every question is archived holds no question. Its
  occurrence fires no round.

### `PULSE-FR-012`

Decline must close the round. The start prompt then shows that the person declined,
and the bot asks nothing and records nothing.

### `PULSE-FR-013`

Start must send the first question. The start prompt then shows that the round
started. The bot sends one question at a time, in the order of the check-in.

### `PULSE-FR-090`

In a round of two or more questions, every text of a question message must start
with the position of the question in the round and the count of the questions of the
round. A round of one question shows no position.

**Why:** In a long round, and after a change asks a question again below, the person
sees which question it is and how many remain.

**Examples:**

- Morning asks 6 questions. The first asks "1/6: How is your mood? (1 bad, 5 great)",
  and after 4 it reads "1/6: How is your mood? 4".
- A change asks the second question again. The old message reads "2/6: How many
  hours did you sleep? (h) asked again below.", and the new one asks "2/6: How many
  hours did you sleep? (h)".
- Midday asks one question: "How is your mood? (1 bad, 5 great)", with no "1/1".
- The check-in loses a question after its round fired. The round keeps its count, and
  its last question reads "6/6".

### `PULSE-FR-089`

The first answer to a question must change its question message to show the answer,
and the bot must then send the next question.

**Example:** "How is your mood? 4" replaces the buttons 1 to 5 and Skip.

### `PULSE-FR-082`

After the last question, the start prompt must show that the round is done. A round
with every question skipped is done.

### `PULSE-FR-083`

After the last question, the bot must send one closing message. It names the
check-in, the count of the values that the round recorded, and the count of the
skipped questions.

**Why:** The start prompt sits above every question, out of sight. The person needs
a sign at the bottom of the chat that the round is over and its answers are kept.

**Examples:**

- Normal case: "Evening" ends with 9 answers and 3 skips. The bot sends "Evening
  check-in done. 9 answers stored, 3 skipped."
- Limit case: "Morning" ends with every one of its 6 questions skipped. The bot
  sends "Morning check-in done. No answer stored, 6 skipped."
- Limit case: "Midday" ends with its one question answered. The bot sends "Midday
  check-in done. 1 answer stored."
- Unwanted case: "Evening" expires after 4 of its 12 questions, or the person
  declines it. The bot sends no closing message.

### `PULSE-FR-016`

Every question must offer Skip. A skip records no value, and the question message
then shows "skipped".

### `PULSE-FR-017`

A question of the type scale, yes or no, or choice must take its answer from a
button. A scale shows one button for each value, and the labels of its two ends in
the text.

**Example:** "How is your mood? (1 bad, 5 great)" with the buttons 1 to 5 and Skip.

### `PULSE-FR-018`

A question of the type number must take its answer from a quick value button or from
a typed reply. A typed number takes a point or a comma. A reply that is no number, or
that falls outside the minimum and the maximum, must get a message that gives the
range, and the question keeps waiting.

**Examples:**

- Normal case: "72,5" on "Weight (kg)" records 72.5.
- Limit case: "250" on a maximum of 250 records 250.
- Unwanted case: "900" gets "Send a number from 30 to 250, or press Skip." The
  question still waits.

### `PULSE-FR-019`

A question of the type text must take its answer from a typed reply of 1 to 1000
characters. A longer reply must get a message that gives the limit, and the question
keeps waiting.

### `PULSE-FR-020`

A question of the type location must take a location that the person shares, from
the button "Send location" or from the attachment menu. Its keyboard holds "Send
location" and "Skip", and the bot removes the keyboard after the answer.

**Why:** Telegram Desktop shares no location from a keyboard button.

**Examples:**

- Normal case: Nina presses "Send location". Pulse records the latitude and the
  longitude, and the keyboard goes away.
- Unwanted case: Nina types "home". The bot answers that it needs a shared location,
  and the question keeps waiting.

### `PULSE-FR-084`

While a round is started, each question that holds an answer or a skip must offer
Change.

**Why:** A person who pressed the wrong button corrects it in the same round, with no
trip to the deck.

**Examples:**

- Normal case: Nina answers 4 to the mood question. Its message reads "How is your
  mood? 4" with the button Change.
- Limit case: Nina skips the weight question. "Weight (kg) skipped" offers Change.
- Limit case: the last answer ends the round, so a Change on it or on an earlier
  question gets the notice of `PULSE-FR-088`.

### `PULSE-FR-085`

A press on Change must ask the question again, with its answer buttons, Skip, and
Keep. Keep must leave the answer as it was.

**Examples:**

- Normal case: Nina presses Change on "How is your mood? 4". The message shows 1 to 5,
  Skip, and Keep.
- Normal case: Nina then presses Keep. The message reads "How is your mood? 4" again,
  with Change.
- Limit case: Change on a location question shows the keyboard "Send location",
  "Skip", and "Keep".
- Limit case: Change on a number question waits for a typed reply, with Skip and Keep.

### `PULSE-FR-086`

A new answer to a question that Change opened must replace its value, and Skip must
remove the value. The value keeps the moment of the occurrence, and takes the moment
of the new answer.

**Examples:**

- Normal case: at 09:20 Nina changes the mood of "Morning" of 09:00 from 4 to 3. The
  round holds one mood value, 3, that occurred at 09:00 and was answered at 09:20.
- Limit case: Nina skips the weight question that Change opened. The round holds no
  weight value, and the message reads "Weight (kg) skipped".
- Limit case: Nina answers a skipped question through Change. The round holds its
  value.
- Limit case: Nina changes a location from the office to home. The value takes the
  place and the day weather of home.

### `PULSE-FR-087`

While a question that Change opened waits, it alone must take an answer. After its
answer or Keep, the question that the person left takes the next answer, and the bot
sends no new question.

**Why:** Two waiting questions of the type number cannot share one typed reply.

**Examples:**

- Normal case: "How many hours did you sleep?" waits. Nina changes the mood to 3. Her
  next typed reply, "8", answers the sleep question.
- Unwanted case: while the mood question waits for its change, Nina presses 4 on "How
  well did you sleep?" or Change on another question. The bot asks her to finish the
  change first, and records nothing.
- Unwanted case: the round expires while the mood question waits for its change. The
  mood value stays 4.

### `PULSE-FR-088`

A press on a button of a round that is done, declined, or expired must record
nothing. A press on an answer button of a question that holds an answer, with no
change open on it, must record nothing. The bot must say that the question is closed.

**Examples:**

- Normal case: Nina presses 3 on the mood question of yesterday. The notice reads
  "This check-in is closed." No value is recorded.
- Unwanted case: Nina presses Change on a question of a round that is done. The same
  notice shows, and the value stays.

### `PULSE-FR-022`

A typed reply or a shared location must reach pulse only while a question of the type
number, text, or location waits for it. Any other message of the person reaches the
rest of the bot as before.

**Why:** A person in the middle of a conversation of another plugin must not answer
a pulse question by accident. `TG-008` gives the conversation the first turn.

## Retired identifiers

| ID             | Retired    | Reason                                                                     |
| -------------- | ---------- | -------------------------------------------------------------------------- |
| `PULSE-FR-014` | 2026-11-29 | A changed answer sends no new question. `PULSE-FR-089` and `PULSE-FR-087`. |
| `PULSE-FR-015` | 2026-11-29 | The round now sends a closing message. `PULSE-FR-082` and `PULSE-FR-083`.  |
| `PULSE-FR-021` | 2026-11-29 | A question that holds an answer offers Change. `PULSE-FR-088`.             |
