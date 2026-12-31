import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { box, boxText, pane, type } from '@/__tests__/__fixtures__/composer/draft-chat-pane'
import { setPointer } from '@/__tests__/__fixtures__/shell/set-pointer'

const SENTENCES = [
  'What is different when this is finished.',
  'Files, screens or branches involved. Type @ to point at one.',
  'What must not change, and how you will check the result.',
]

const shown = () => SENTENCES.filter((sentence) => screen.queryByText(sentence))

beforeEach(() => {
  localStorage.clear()
  setPointer('coarse')
})

describe('NewThreadHints', () => {
  it.each([
    { pointer: 'coarse' as const, told: SENTENCES },
    { pointer: 'fine' as const, told: [] },
  ])('says what a good start names with a $pointer pointer: $told.length', ({ pointer, told }) => {
    setPointer(pointer)
    render(pane())

    expect(shown()).toEqual(told)
  })

  it('goes away with the first character and is not part of the message', async () => {
    render(pane())
    expect(boxText()).toBe('')

    await type('f')

    expect(shown()).toEqual([])
    expect(boxText()).toContain('f')
    expect(box()).not.toHaveAccessibleDescription()
  })

  it('is read as the hint of the field and not as texts of its own', () => {
    render(pane())

    expect(box()).toHaveAccessibleDescription(
      `Goal ${SENTENCES[0]} Where ${SENTENCES[1]} Keep ${SENTENCES[2]}`,
    )
    expect(screen.queryAllByRole('term')).toEqual([])
    expect(screen.queryAllByRole('definition')).toEqual([])
  })

  it.each([...SENTENCES, 'Where'])('takes the cursor to the message on a press on "%s"', (text) => {
    render(pane({ isActive: false }))
    expect(box()).not.toHaveFocus()

    fireEvent.mouseDown(screen.getByText(text))

    expect(box()).toHaveFocus()
  })
})
