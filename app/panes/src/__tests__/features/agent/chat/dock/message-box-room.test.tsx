import { render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { setPointer } from '@/__tests__/__fixtures__/shell/set-pointer'
import { observeResizes } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { tellMessageBoxRoom } from '@/features/agent/chat/dock/message-box-room'

const PAGE_HEIGHT = 800

function heardByTheApp() {
  const post = vi.spyOn(enterShell(), 'post')
  return () => post.mock.calls.map(([text]) => JSON.parse(text) as unknown)
}

function laidOut(box: HTMLElement, top: number) {
  Object.defineProperty(box, 'offsetHeight', { configurable: true, value: PAGE_HEIGHT - top })
  Object.defineProperty(box, 'offsetTop', { configurable: true, value: top })
}

function tellLaidOut(box: HTMLElement | null, top: number) {
  if (box) laidOut(box, top)
  return tellMessageBoxRoom(box)
}

function Box({ top }: { top: number }) {
  return <div ref={(box) => tellLaidOut(box, top)} />
}

const dock = (height: number) => ({ sdk: 1, kind: 'pane.setDock', height })

describe('the room of the message box', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    leaveShell()
  })

  it('is told to the phone, again when it changes, and as none once the box is gone', () => {
    setPointer('coarse')
    vi.stubGlobal('innerHeight', PAGE_HEIGHT)
    const observed = observeResizes()
    const heard = heardByTheApp()
    const { container, unmount } = render(<Box top={700} />)
    const box = container.firstElementChild as HTMLElement
    const resized = () => observed.get(box)?.([], {} as ResizeObserver)
    resized()
    laidOut(box, 640)
    resized()
    unmount()
    expect(heard()).toEqual([dock(100), dock(160), dock(0)])
  })

  it('is no matter for a desktop', () => {
    setPointer('fine')
    const heard = heardByTheApp()
    render(<Box top={700} />).unmount()
    expect(heard()).toEqual([])
  })
})
