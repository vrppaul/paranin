---
id: 1
title: Reading slowly
description: Why a page read twice is read once.
status: published
published: 2026-11-10T09:00+01:00
updated: 2026-11-12
tags: [reading, terminals]
discussions:
  - {site: Lobsters, address: "https://lobsters.example.test/s/slow"}
---
A page read twice is read once, if the first reading was *slow*.[^source]

## What a reader keeps

| Reading | Kept |
| --- | --- |
| Fast | Little |
| Slow | **Most** |

- the margins
- the notes
  - in pencil[^pencil]
  - in ink

> A book is read with a pencil.
>
> Twice, with a pen.

![A noted margin](margin.png "The margin, where a slow reader writes back.")

```widget ReadingPace
alt: Two readers of one page, the slow one keeping three notes where the fast one keeps none.
caption: Slow the pace, and the margin fills.
pace: slow
```

```mermaid
sequenceDiagram
    accTitle: A second reading
    accDescr: The reader asks the page twice, and the margin keeps what the second reading answers.
    %% ours
    participant Reader
    participant Page as The page
    Reader->>Page: read
    Page->>Reader: words
    %% new
    Reader->>Margin: a note
```

### In a terminal

3. open the file
4. read it with `less`

```go
// slowly reads a page twice, aloud
func slowly(page string) int {
	fmt.Println("slowly", page)
	return len(page) * 2
}
```

```sh
less "$HOME/notes"
```

See [the reader's notes](https://notes.example.test/slow), or write to <mira@example.test>.[^source]

## Afterwards

A page kept is a page read again, as [what a reader keeps](/blog/reading-slowly#what-a-reader-keeps) says, and
[the tool](/projects/tidy-tool) that tidies it.

```widget ReadingPace
alt: The same two readers a week later, the slow one still keeping its notes.
pace: slow
```

> A slow reader keeps the first lines.
>
> …
>
> And folds the rest away, until a second look.

```card
domain: notes.example.test
signature: ok
item: A year of margins
amount: 4.00 USD
payee: Margins Ltd
note: new, never paid before
tick: Remember this payee
actions: [confirm, decline]
alt: A card asking for four dollars for a year of margins, from a payee never paid before.
caption: What the reader is asked before paying.
```

```compare
alt: One reading against two, the second answering what the first left in the margin.
caption: One reading, or two.
variants:
  - title: One reading
    diagram: |
      sequenceDiagram
        accDescr: The reader asks the page once.
        Reader->>Page: read
  - title: Two readings
    diagram: |
      sequenceDiagram
        accDescr: The reader asks the page twice.
        Reader->>Page: read
        Reader->>Page: read again
```

| | One reading | Two readings |
| --- | --- | --- |
| Notes kept | Few | **Most** |

***

What stays is what was argued with.

[^pencil]: A soft one, which rubs out.
[^source]: Mira Example, on her own reading.
