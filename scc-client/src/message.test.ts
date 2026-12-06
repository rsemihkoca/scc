import { expect, it } from 'vitest'
import { fill, sample, variableLabel } from '@/message'

it('fills known placeholders with marked sample values even with padding inside the braces', () => {
  expect(fill('Merhaba {{ first_name }}, {{city}}!')).toEqual([
    { text: 'Merhaba ', name: false },
    { text: 'Ayşe', name: true },
    { text: ', ', name: false },
    { text: 'İstanbul', name: true },
    { text: '!', name: false },
  ])
})

it('leaves an unknown placeholder unmarked next to a known one', () => {
  expect(fill('{{first_name}}{{unknown}}')).toEqual([
    { text: 'Ayşe', name: true },
    { text: '{{unknown}}', name: false },
  ])
})

it('leaves template-like expressions as literal text', () => {
  expect(fill('{{ .Env.X }}')).toEqual([{ text: '{{ .Env.X }}', name: false }])
})

it('returns no preview parts for an empty message', () => {
  expect(fill('')).toEqual([])
})

it('provides a nonblank editor label for every sample placeholder', () => {
  expect(Object.keys(variableLabel).sort()).toEqual(Object.keys(sample).sort())
  for (const label of Object.values(variableLabel)) expect(label).toMatch(/\S/)
})
