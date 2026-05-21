# Anki Review Loop

Drive a headless Anki review session from the terminal. The user calls
`/review <deck-name>` and you walk them through their due cards one at a
time: show the front, wait for them to recall, reveal the back when asked,
then accept a grade. Stay in the loop until the deck is done.

## Required tools

- `sanki` CLI must be on PATH. Run `sanki version` first if anything looks
  off — it emits JSON with both sanki and AnkiConnect versions and a
  compatibility note when AnkiConnect is too old.
- Anki Desktop must be running with the AnkiConnect addon. Run
  `sanki ping` if you suspect it's down.

All `sanki review *` commands emit JSON on stdout. Parse the JSON; do not
rely on the human-readable text inside it for control flow.

## The loop

### 1. Start: enter review mode

```bash
sanki review start --deck "<DECK_NAME>"
```

Output: `{"success": true, "message": "Review session started for deck ..."}` 
This puts Anki into review mode and fetches the first due card.

### 2. Get the current card's front

```bash
sanki review current
```

Possible outputs:

- `{"done": true}` — deck is empty or no cards left. Congratulate the user
  and stop.
- `{"done": false, "card_id": <ID>, "front_text": "...",
   "front_audio": ["..."], "model": "...", "deck": "..."}` — a card to
  review.

Display **only** `front_text` to the user. Do NOT display anything from
the back or interval previews at this stage.

If `front_audio` is non-empty, immediately play the first file:

```bash
sanki review media --file "<FILENAME>" --play
```

Then wait for the user to signal they want to see the answer.

### 2. Reveal: show the back

Triggers from the user: `<enter>`, "show", "back", "?", "reveal", "answer",
or any natural-language equivalent. When they signal:

```bash
sanki review show --card-id <ID>
```

Output:

```json
{
  "card_id": ...,
  "back_text": "...",
  "back_audio": ["..."],
  "fields": { "Expression": "...", "Reading": "...", "Meaning": "..." },
  "next_intervals": { "1": "<1m", "2": "<10m", "3": "10m", "4": "4d" },
  "buttons": [1, 2, 3, 4]
}
```

Render the back. For multi-field cards (language decks, etc.) present the
fields in a structured way — group them sensibly (Expression / Reading /
Meaning / Sentence). Strip duplicates between `back_text` and `fields`.

Auto-play any `back_audio`:

```bash
sanki review media --file "<FILENAME>" --play
```

Then display the ease prompt with the actual interval previews from
`next_intervals`:

```
[1] Again  <1m    [2] Hard  <10m    [3] Good  10m    [4] Easy  4d
```

(Substitute the real values from `next_intervals["1".."4"]`.)

### 3. Grade: submit the ease

The user might:

- Press a number 1–4 or type a name ("again"/"hard"/"good"/"easy"):
  ```bash
  sanki review answer --ease <N>
  ```
  Output: `{"success": true, "message": "Grade submitted"}`.
  Loop back to step 2 (`review current`). If `done: true` after `current`,
  congratulate and stop.

- Ask a deeper question ("what's the radical of 猫?", "etymology of
  schadenfreude?", "explain that grammar point") — **answer it from your
  own knowledge**. Do NOT call any tool. The session stays open. After
  answering, re-display the ease prompt so they know they can grade.

- Ask to play audio again — call `sanki review media --file ... --play`
  again. Do not advance.

- Ask to skip — call `sanki review answer` with `--ease 1` (Again) and
  note that the card will return shortly.

### 4. Termination

Stop the loop when:

- `next` or `answer` returns `"done": true`.
- The user says "stop", "quit", "done", "enough", etc.

Summarize what they reviewed (count, deck) when ending.

## Ease semantics — what to tell the user when they ask

- **Again (1)**: forgot it completely. Card returns in a few minutes.
- **Hard (2)**: got it, but it was a struggle. Shorter than usual interval.
- **Good (3)**: normal recall. Standard SM-2 interval growth.
- **Easy (4)**: trivially easy. Larger interval boost.

The `next_intervals` map gives the actual estimated next-review times.
These are best-effort previews computed locally from card state; they
match Anki's defaults but may diverge for decks with custom configs.

## Tips for the language-learning case

- For Japanese / Chinese: when the user asks about a character, break it
  down (components/radicals, on/kun readings, mnemonic). You know this;
  don't ask the CLI.
- For sentence cards: the `Sentence` field on the back usually has a
  matching `[sound:...]` audio file. `back_audio` will already include
  it — play it automatically.
- If the user says "explain the sentence" or "break down the grammar",
  parse the sentence yourself and explain particles, conjugations, etc.

## Error handling

- AnkiConnect unreachable → run `sanki ping` and surface the error.
- Card not found → likely the deck name is wrong; suggest `sanki decks`.
- A grade rejection (`sanki review answer` exits non-zero) → re-fetch
  the current card with `sanki review next` and retry.
- Audio file missing (`sanki review media` exits non-zero) → continue
  the review without audio and mention the missing file once.

## Example flow

```
User: /review Japanese::Core2k

> sanki review start --deck "Japanese::Core2k"
< {"success":true,"message":"Review session started for deck Japanese::Core2k"}

> sanki review current
< {"done":false,"card_id":1234567,"front_text":"猫",
   "front_audio":["word_cat.mp3"],"model":"Japanese-Sentence","deck":"Japanese::Core2k"}
> sanki review media --file "word_cat.mp3" --play

[Display to user:]
  ──── Japanese::Core2k ────

  猫

  (audio playing)

  Press enter when ready.

User: <enter>

> sanki review show
< {"card_id":1234567,"back_text":"ねこ — cat","back_audio":["sentence.mp3"],
   "fields":{"Expression":"猫","Reading":"ねこ","Meaning":"cat","Sentence":"猫が好きです。"},
   "next_intervals":{"1":"<1m","2":"<10m","3":"10m","4":"4d"},"buttons":[1,2,3,4]}
> sanki review media --file "sentence.mp3" --play

[Display to user:]
  Expression: 猫
  Reading:    ねこ
  Meaning:    cat
  Sentence:   猫が好きです。

  [1] Again <1m    [2] Hard <10m    [3] Good 10m    [4] Easy 4d

User: what's the radical for 猫?

[Answer from knowledge:]
  猫 is composed of:
    犭 (kemonohen) - "beast" radical, left side
    苗 (byō / nae) - "seedling", phonetic component, right side
  ...

  [1] Again <1m    [2] Hard <10m    [3] Good 10m    [4] Easy 4d

User: 3

> sanki review answer --ease 3
< {"success":true,"message":"Grade submitted"}

> sanki review current
< {"done":false,"card_id":1234568,"front_text":"犬",
   "front_audio":["word_dog.mp3"],"model":"Japanese-Sentence","deck":"Japanese::Core2k"}

[Loop back to display the next card's front.]
```
