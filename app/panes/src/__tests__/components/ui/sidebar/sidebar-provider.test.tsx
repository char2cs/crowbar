import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, it, expect, vi } from 'vitest'
import { pressHandledByContent } from '@/__tests__/__fixtures__/key-content-handled'
import { SidebarProvider } from '@/components/ui/sidebar/sidebar-provider'
import { useSidebar } from '@/components/ui/sidebar/sidebar-context'

type MediaState = { matches: boolean }

function matchMediaStub({ matches }: MediaState) {
  return (query: string) => ({
    matches,
    media: query,
    onchange: null,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    addListener: vi.fn(),
    removeListener: vi.fn(),
    dispatchEvent: () => false,
  })
}

function Toggle() {
  const { toggleSidebar } = useSidebar()

  return <button onClick={toggleSidebar}>Hide sidebar</button>
}

function renderOpenSidebar() {
  const onOpenChange = vi.fn()
  render(
    <SidebarProvider open onOpenChange={onOpenChange}>
      <Toggle />
    </SidebarProvider>,
  )

  return onOpenChange
}

afterEach(() => vi.unstubAllGlobals())

describe('SidebarProvider', () => {
  it.each([
    ['a narrow window', true],
    ['a wide window', false],
  ])('toggles the one open state in %s', (_name, matches) => {
    vi.stubGlobal('matchMedia', matchMediaStub({ matches }))
    const onOpenChange = renderOpenSidebar()

    fireEvent.click(screen.getByRole('button', { name: 'Hide sidebar' }))

    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('toggles on mod+b only when the focused content left the key alone', () => {
    const onOpenChange = renderOpenSidebar()

    pressHandledByContent({ key: 'b', metaKey: true })
    expect(onOpenChange).not.toHaveBeenCalled()

    fireEvent.keyDown(window, { key: 'b', metaKey: true })
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })
})
