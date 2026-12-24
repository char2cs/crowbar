import { followTheme, page } from '@crowbar/pane-sdk'
import { cleanup, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useDialogPage } from '@/discard/use-dialog-page'

const setHeight = vi.fn()
const unfollow = vi.fn()
const observers: { resize: () => void; disconnect: () => void }[] = []

vi.mock('@crowbar/pane-sdk', () => ({ followTheme: vi.fn(), page: vi.fn() }))

class Observer {
  disconnect = vi.fn()
  observe = vi.fn()
  resize: () => void

  constructor(resize: () => void) {
    this.resize = resize
    observers.push(this)
  }
}

function Page() {
  return <section ref={useDialogPage()}>body</section>
}

beforeEach(() => {
  observers.length = 0
  setHeight.mockReset()
  unfollow.mockReset()
  vi.mocked(page).mockReturnValue({ setHeight } as unknown as ReturnType<typeof page>)
  vi.mocked(followTheme).mockReturnValue(unfollow)
  vi.stubGlobal('ResizeObserver', Observer)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('useDialogPage', () => {
  it('follows the theme and tells the shell the height of the page as it changes', () => {
    const { container, unmount } = render(<Page />)
    const body = container.querySelector('section') as HTMLElement
    Object.defineProperty(body, 'offsetHeight', { value: 312 })

    observers[0]?.resize()

    expect(setHeight).toHaveBeenCalledWith(312)
    expect(followTheme).toHaveBeenCalledOnce()

    unmount()
    expect(observers[0]?.disconnect).toHaveBeenCalled()
    expect(unfollow).toHaveBeenCalled()
  })
})
