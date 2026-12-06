// How a message looks to one person: each {{variable}} filled with a sample value, kept apart so
// the preview can mark it. The server is the authority on which variable goes where and on limits.
export const sample: Record<string, string> = { first_name: 'Ayşe', last_name: 'Yılmaz', city: 'İstanbul' }
export const sampleName = sample['first_name']!

// The variables' names as the editor offers them.
export const variableLabel: Record<string, string> = { first_name: 'First name', last_name: 'Last name', city: 'City' }

export type Part = { text: string; name: boolean }

const variable = /(\{\{\s*[a-z_]+\s*\}\})/

export function fill(text: string): Part[] {
  return text.split(variable).filter((s) => s !== '').map((s) => {
    const m = /^\{\{\s*([a-z_]+)\s*\}\}$/.exec(s)
    return m && sample[m[1]!] !== undefined ? { text: sample[m[1]!]!, name: true } : { text: s, name: false }
  })
}

// Characters with the samples in: what the counter shows while editing.
export const length = (text: string): number => [...fill(text).map((p) => p.text).join('')].length
