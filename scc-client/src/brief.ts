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
