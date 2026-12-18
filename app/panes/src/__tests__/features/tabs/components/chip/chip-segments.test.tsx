import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { renderSegments } from '@/features/tabs/components/chip/chip-segments'
import type { SlotSegment } from '@/sdk/slot/field/slot-segment'

describe('renderSegments', () => {
  it.each([
    {
      name: 'renders one span per segment with its text',
      segments: [
        { text: '+1', tone: 'positive', mono: false },
        { text: '-2', tone: 'negative', mono: false },
      ] as SlotSegment[],
      texts: ['+1', '-2'],
    },
    { name: 'renders nothing for no segments', segments: [] as SlotSegment[], texts: [] },
  ])('$name', ({ segments, texts }) => {
    const { container } = render(<div>{renderSegments(segments)}</div>)
    expect([...container.querySelectorAll('span')].map((node) => node.textContent)).toEqual(texts)
  })
})
