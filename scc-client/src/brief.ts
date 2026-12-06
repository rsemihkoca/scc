// A brief's text in its two parts: what the marketer wrote, and what clarification settled. The
// server appends each answer as "\n(Clarified: question → answer)" (brief.WithAnswers, the only
// writer: a marketer cannot type the marker), so the split is exact.
export type Clarification = { question: string; answer: string }
export type BriefParts = { said: string; clarified: Clarification[] }

const marker = /\n\(Clarified: ([\s\S]*?) → ([\s\S]*?)\)(?=\n\(Clarified: |$)/g

export function briefParts(text: string): BriefParts {
  const clarified: Clarification[] = []
  for (const m of text.matchAll(marker)) clarified.push({ question: m[1]!, answer: m[2]! })
  const first = text.search(/\n\(Clarified: /)
  return { said: first < 0 ? text : text.slice(0, first), clarified }
}

// How a version reads: the AI's one-brief rewrite once it is there, else the marketer's words with
// the answers after them.
export function versionText(v: { text: string; restated: string }): string {
  if (v.restated) return v.restated
  const p = briefParts(v.text)
  return [p.said, ...p.clarified.map((c) => c.answer)].join(' ')
}

// added: new in this version; removed: in the version before, gone in this one (shown struck).
export type Piece = { text: string; added: boolean; removed?: boolean }

// What changed from one version to the next, word by word (longest common subsequence): the words
// of after, each marked if it is new. Spaces stay with the words, so the text reads as written.
export function diffWords(before: string, after: string): Piece[] {
  const a = before.split(/(\s+)/).filter((w) => w !== '')
  const b = after.split(/(\s+)/).filter((w) => w !== '')
  const lcs: number[][] = Array.from({ length: a.length + 1 }, () => new Array<number>(b.length + 1).fill(0))
  for (let i = a.length - 1; i >= 0; i--) {
    for (let j = b.length - 1; j >= 0; j--) {
      lcs[i]![j] = a[i] === b[j] ? lcs[i + 1]![j + 1]! + 1 : Math.max(lcs[i + 1]![j]!, lcs[i]![j + 1]!)
    }
  }
  const out: Piece[] = []
  let i = 0
  let j = 0
  while (i < a.length || j < b.length) {
    if (i < a.length && j < b.length && a[i] === b[j]) { out.push({ text: b[j]!, added: false }); i++; j++ }
    else if (i < a.length && (j >= b.length || lcs[i + 1]![j]! >= lcs[i]![j + 1]!)) {
      if (!/^\s+$/.test(a[i]!)) out.push({ text: a[i]!, added: false, removed: true })
      else out.push({ text: a[i]!, added: false, removed: true })
      i++
    } else { out.push({ text: b[j]!, added: !/^\s+$/.test(b[j]!) }); j++ }
  }
  // neighbouring added words (and the spaces between them) read as one phrase
  // A change reads as one hunk: everything taken out (struck), then everything put in (purple),
  // not word by word interleaved. Unchanged words between two changes end the hunk.
  const result: Piece[] = []
  let removed: string[] = []
  let added: string[] = []
  const flush = () => {
    if (removed.length) result.push({ text: removed.join(' '), added: false, removed: true })
    if (removed.length && added.length) result.push({ text: ' ', added: false })
    if (added.length) result.push({ text: added.join(' '), added: true })
    removed = []
    added = []
  }
  for (const p of out) {
    if (/^\s+$/.test(p.text)) {
      if (removed.length || added.length) continue // spaces inside a hunk are rebuilt by join
      result.push(p)
    } else if (p.removed) removed.push(p.text)
    else if (p.added) added.push(p.text)
    else {
      if (removed.length || added.length) { flush(); result.push({ text: ' ', added: false }) }
      result.push(p)
    }
  }
  flush()
  return result.reduce<Piece[]>((acc, p) => {
    const last = acc.at(-1)
    if (last && !last.added && !last.removed && !p.added && !p.removed) last.text += p.text
    else acc.push({ ...p })
    return acc
  }, [])
}
