// How a message looks to one person: {{first_name}} filled with a sample name, kept apart so the
// preview can mark it. The server is the authority on limits (it returns problems on save).
export const sampleName = 'Ayşe'

export type Part = { text: string; name: boolean }

export function fill(text: string): Part[] {
  return text.split(/(\{\{\s*first_name\s*\}\})/).filter((s) => s !== '')
    .map((s) => (/^\{\{\s*first_name\s*\}\}$/.test(s) ? { text: sampleName, name: true } : { text: s, name: false }))
}

// Characters with the sample name in: what the counter shows while editing.
export const length = (text: string): number => [...fill(text).map((p) => p.text).join('')].length
