import { describe, expect, it } from 'vitest'
import { briefParts, diffWords, versionText } from '@/brief'

const said = 'İstanbul’daki müşterileri seç.'
const clarified = `${said}\n(Clarified: Hangi kanal? → E-posta (izinli))\n(Clarified: Hangi dönem? → Son 30 gün.)`

describe('briefParts', () => {
  it('keeps a brief without answers intact', () => {
    const text = `${said}\nYalnızca üyeler.`
    expect(briefParts(text)).toEqual({ said: text, clarified: [] })
  })

  it('separates clarification questions and answers in order without stripping parentheses', () => {
    expect(briefParts(clarified)).toEqual({
      said,
      clarified: [
        { question: 'Hangi kanal?', answer: 'E-posta (izinli)' },
        { question: 'Hangi dönem?', answer: 'Son 30 gün.' },
      ],
    })
  })
})

describe('versionText', () => {
  it('uses the restatement instead of the original brief and answers when available', () => {
    const restated = 'Son 30 gündeki izinli e-posta müşterilerini seç.'
    expect(versionText({ text: clarified, restated })).toBe(restated)
  })

  it('appends just the answers to the original brief before it is restated', () => {
    expect(versionText({ text: clarified, restated: '' })).toBe(`${said} E-posta (izinli) Son 30 gün.`)
  })
})

describe('diffWords', () => {
  it('groups a Turkish phrase replacement into a removed hunk followed by an added hunk', () => {
    expect(diffWords('Bu hafta eski üyeleri seç.', 'Bu hafta yeni müşterileri seç.')).toEqual([
      { text: 'Bu hafta ', added: false },
      { text: 'eski üyeleri', added: false, removed: true },
      { text: ' ', added: false },
      { text: 'yeni müşterileri', added: true },
      { text: ' seç.', added: false },
    ])
  })

  it('keeps unchanged text, including its whitespace, in one unmarked piece', () => {
    const text = 'İstanbul\nve  İzmir'
    expect(diffWords(text, text)).toEqual([{ text, added: false }])
  })
})
