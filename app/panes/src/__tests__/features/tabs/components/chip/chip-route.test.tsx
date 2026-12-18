import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ChipRoute } from '@/features/tabs/components/chip/chip-route'
import type { SlotChip } from '@/sdk/slot/composer/slot-chip'

function chip(texts: string[]): SlotChip {
  return {
    extensionId: 'ext',
    segments: texts.map((text) => ({ text, tone: 'neutral', mono: false })),
  }
}

describe('ChipRoute', () => {
  it.each([
    { name: 'joins the segment texts', texts: ['shop', '/', 'main'], text: 'shop/main' },
    { name: 'renders one segment', texts: ['main'], text: 'main' },
    { name: 'renders nothing for no segments', texts: [], text: '' },
  ])('$name', ({ texts, text }) => {
    render(<ChipRoute chip={chip(texts)} />)
    expect(screen.getByTestId('chat-thread-header-route').textContent).toBe(text)
  })
})
