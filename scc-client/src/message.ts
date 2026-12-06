// How a message looks to one person: each {{variable}} filled with a sample value, kept apart so
// the preview can mark it. The server is the authority on which variable goes where and on limits.
export const sample: Record<string, string> = {
  first_name: 'Ayşe', last_name: 'Yılmaz', full_name: 'Ayşe Yılmaz', city: 'İstanbul', country: 'TR', age: '34',
  member_since: 'Mart 2024', last_purchase_product: 'Revitalift Serum', last_purchase_category: 'skincare',
  last_purchase_date: '12 Kasım 2026', last_cart_product: 'Elvital Şampuan', purchase_count: '3', total_spent: '1.250 TL',
}
export const sampleName = sample['first_name']!

// The variables' names as the editor offers them.
export const variableLabel: Record<string, string> = {
  first_name: 'First name', last_name: 'Last name', full_name: 'Full name', city: 'City', country: 'Country', age: 'Age',
  member_since: 'Member since', last_purchase_product: 'Last purchased product', last_purchase_category: 'Last purchased category',
  last_purchase_date: 'Last purchase date', last_cart_product: 'Last product left in the cart', purchase_count: 'Number of purchases',
  total_spent: 'Total spent',
}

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
