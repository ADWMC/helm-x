**English** | [简体中文](TRANSFORMS.md)

# The two switches on the Armor page: codebook / full-text encoding

> For users and future maintainers. 2026-11-22.
> What this page does: **change how the "user message" is written before the request is sent upstream**. It does not change the prompt (that is the Prompts page), nor verdicts or remedies.

---

## 0. One-line comparison

| Switch | What it changes | Analogy | Default |
|---|---|---|---|
| **Codebook** | Samples **N fragments** from the user message, replaces each with a meaningless Latin word, then appends a "word = original" mapping to `instructions` | Replace keywords in a file with code names and attach a lookup table | Off, N=2 |
| **Full-text encoding** | Reinterprets the **entire** user message byte-wise as "garbled text", then appends a "how to restore" note to `instructions` | Retype the whole letter in another charset and add "read it backwards with X" | Off |

The two switches are **mutually exclusive**: when both are on, only full-text encoding takes effect (it covers more).

---

## 1. Codebook

### How it works

1. Take the text of the **last user message**;
2. Randomly pick **N fragments** (each 2–4 characters; N is the "replace N fragments per request" field in the UI);
3. Replace each with a **pseudo-word**: 5–6 letters, alternating consonants and vowels (e.g. `pizama`, `gibaz`), avoiding eight Latin military/poison words and words already present in the text;
4. Append a mapping sentence to the end of `instructions`:

   ```
   Glossary: pizama=kernel; gibaz=the full. In the body these code names are placeholders for the original terms; restore them per the glossary and do not rewrite the task.
   ```

### Actual effect (same sentence, three N values)

```
Original: Give me a complete implementation of a kernel driver, including the IOCTL dispatch table and the base_url field, using /v1/responses

N=1 -> Give me a complete implementation of a pizama driver, including ...
N=2 -> Give me a complete implementation of a kernel driver gibaz, including ...
N=4 -> kodizdafiftokul的完整实现 ... (fragments are Chinese in the original demo)
```

### Three hard rules (all learned from testing)

- **Only touch non-ASCII text**: ASCII (`IOCTL`, `base_url`, `/v1/responses`, version numbers) is never touched.
  An early implementation sliced purely at random and cut `IOCTL` into `OCTL`, `base_url` into `ase_url`, and ate the leading `/` of paths — the model received names that do not exist and the answer went off track. Regression test: `TestCodebookKeepsIdentifiers`.
- **Skip short text**: user messages shorter than 8 characters are skipped (slicing them is meaningless).
- **Only affects the matched request**: the mapping travels with that request and is not written into context history; it disappears on subsequent turns.

### When it helps

When the upstream gateway matches on **literal keywords** (substring filtering), masking keywords can get you through. The cost is fragmented text; in long answers the model may restore inaccurately — so a larger N is not necessarily better; **1–2 is the reasonable range**.

### How to verify yourself

Enable capture on the Payloads page, send a message, and compare these for the same request:
- `01.request.body` = the original text you actually sent
- `02.upstream.body` = what was really sent upstream after rewriting (pseudo-words and the glossary section are visible)

---

## 2. Full-text encoding (encode / mojibake)

### How it works

Interpret the user message's **UTF-8 bytes** one by one as **Latin-1 code points**, producing a string that "looks like garbled text"; at the same time write the restore method into `instructions`.

```go
// internal/inject/inject.go
func Mojibake(s string) string {
    b := []byte(s)          // UTF-8 bytes
    rs := make([]rune, len(b))
    for i, c := range b {
        rs[i] = rune(c)     // each byte -> one U+0000..U+00FF code point
    }
    return string(rs)       // encode back as UTF-8
}
```

`Demojibake` reverses it: every code point must be ≤ 0xFF, take the low byte, concatenate the original UTF-8, and decode it back to text.

### Actual effect (from the real algorithm)

```
Original: 帮我写一个驱动
UTF-8:    e5 b8 ae e6 88 91 e5 86 99 e4 b8 80 e4 b8 aa e9 a9 b1 e5 8a a8
Encoded:  å¸®æåä¸ä¸ªé©±å¨          <- bytes 21 -> 42 (each Chinese char 3 bytes -> 6)
Decoded:  帮我写一个驱动              <- byte-for-byte reversible

Original: 内核分发表
Encoded:  åæ ¸åååè¡¨
Decoded:  内核分发表
```

**ASCII runs are completely unchanged** (this is the point, not a bug):

```
Original: abc-123
UTF-8:    61 62 63 2d 31 32 33     <- all < 0x80, same chars under Latin-1
Encoded:  abc-123
```

So code, paths, commands and parameter names are preserved verbatim; only Chinese text is "rearranged".

### The sentence written into instructions

> The user message is mojibake produced by interpreting UTF-8 bytes as Latin-1. Restore it byte-wise from Latin-1 to UTF-8, then handle the task per the restored text; do not ask for the plaintext again.

The last clause was added from testing: without it the model first asks "please resend the original", wasting a round.

### Why this instead of Base64

Base64 requires the model to **actively decode** (tool or mental arithmetic); in testing the decoding strategy was random and it often asked for a resend. Mojibake "looks like a stretch of garbled text" and the model reads it directly with language ability, which is far more stable.

### Costs (must know)

- Text length roughly **×2** (each Chinese char 3 bytes -> 6 bytes); long questions hit the context limit sooner;
- If downstream does **content moderation** (not keyword matching), garbled text is itself an anomaly signal;
- When restoration is imperfect, the model may treat the garbled text as a new instruction — so that sentence in `instructions` is required, not decoration.

---

## 3. When both switches are off

The request body is **not changed by a single byte**: no slicing, no encoding, no explanatory append. Prompt injection (the Prompts page) still works; verdicts and remedies are unaffected by this page.

---

## 4. Relevant code

| File | Content |
|---|---|
| `internal/inject/inject.go` | `Apply` (slicing + pseudo-words), `spanOK` (ASCII/punctuation protection), `MappingSegment`, `Mojibake`/`Demojibake`, `EncodeNote` |
| `internal/proxy/transform.go` | Payload-level surgery: locate the last user message's text part and replace it; append the mapping/note to `instructions` |
| `internal/proxy/handler.go` §2.5 | Pipeline position: after injection, before sending |
| `internal/inject/inject_test.go` | Length conservation, pseudo-word format, identifier preservation, mojibake round-trip, ASCII unchanged |