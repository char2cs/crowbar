import { vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'

const PAGE_HEIGHT = 800
const BOX_TOP = 700

export function hearDockRooms(): () => number[] {
  setDevice('phone')
  vi.stubGlobal('innerHeight', PAGE_HEIGHT)
  vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(PAGE_HEIGHT - BOX_TOP)
  vi.spyOn(HTMLElement.prototype, 'offsetTop', 'get').mockReturnValue(BOX_TOP)
  const post = vi.spyOn(enterShell(), 'post')
  return () =>
    post.mock.calls
      .map(([text]) => JSON.parse(text) as { kind: string; height: number })
      .filter((frame) => frame.kind === 'pane.setDock')
      .map((frame) => frame.height)
}

export function dockRoomsDuring(show: () => void): number[] {
  const rooms = hearDockRooms()
  show()
  leaveShell()
  vi.unstubAllGlobals()
  return rooms()
}
