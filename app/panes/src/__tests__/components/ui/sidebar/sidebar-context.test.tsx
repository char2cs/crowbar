import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SidebarProvider } from '@/components/ui/sidebar/sidebar-provider'
import { useSidebar, useSidebarOptional } from '@/components/ui/sidebar/sidebar-context'

function Probe() {
  const { open } = useSidebar()

  return <span>{open ? 'open' : 'closed'}</span>
}

function OptionalProbe() {
  return <span>{useSidebarOptional() ? 'inside' : 'outside'}</span>
}

describe('useSidebar', () => {
  it.each([
    [true, 'open'],
    [false, 'closed'],
  ])('reads open=%s from the provider as %s', (open, text) => {
    render(
      <SidebarProvider open={open}>
        <Probe />
      </SidebarProvider>,
    )

    expect(screen.getByText(text)).toBeInTheDocument()
  })

  it('throws outside a provider', () => {
    vi.spyOn(console, 'error').mockImplementation(() => undefined)

    expect(() => render(<Probe />)).toThrow('useSidebar must be used within a SidebarProvider.')
    vi.restoreAllMocks()
  })
})

describe('useSidebarOptional', () => {
  it.each([
    [
      'inside',
      <SidebarProvider key="p">
        <OptionalProbe />
      </SidebarProvider>,
    ],
    ['outside', <OptionalProbe key="n" />],
  ])('reports being %s a provider', (text, tree) => {
    render(tree)

    expect(screen.getByText(text)).toBeInTheDocument()
  })
})
