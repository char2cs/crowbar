import { act, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useFocusOnShow } from '@/features/agent/composer/new-thread-footer/chip/use-list-focus'

function Shown({ listed, typed }: { listed: boolean; typed: boolean }) {
  const { show, noteTyping } = useFocusOnShow()
  if (typed) noteTyping()
  return (
    <>
      <textarea aria-label="Message" autoFocus />
      {listed && <input aria-label="Search" ref={show} />}
    </>
  )
}

const frame = () => act(() => new Promise((done) => window.requestAnimationFrame(done)))

describe('useFocusOnShow', () => {
  it.each([
    ['takes the keyboard to what appears', false, 'Search'],
    ['leaves it with a message typed into', true, 'Message'],
  ])('%s', async (_name, typed, holder) => {
    const view = render(<Shown listed={false} typed={typed} />)

    view.rerender(<Shown listed typed={typed} />)
    await frame()

    expect(screen.getByRole('textbox', { name: holder })).toHaveFocus()
  })
})
