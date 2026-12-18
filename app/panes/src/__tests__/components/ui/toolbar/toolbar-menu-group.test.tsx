import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DropdownMenu, DropdownMenuContent } from '@/components/ui/dropdown/dropdown-menu'
import { ToolbarMenuGroup } from '@/components/ui/toolbar/toolbar-menu-group'

function renderGroup(props: { label?: string }) {
  return render(
    <DropdownMenu open>
      <DropdownMenuContent>
        <ToolbarMenuGroup {...props}>
          <div>entry</div>
        </ToolbarMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>,
  )
}

describe('ToolbarMenuGroup', () => {
  it('renders its children and a separator', async () => {
    renderGroup({})

    expect(await screen.findByText('entry')).toBeInTheDocument()
    expect(screen.getAllByRole('separator').length).toBeGreaterThan(0)
  })

  it.each([['Colors'], ['Sizes']])('renders the %s label when given', async (label) => {
    renderGroup({ label })

    expect(await screen.findByText(label)).toBeInTheDocument()
  })

  it('renders no label by default', async () => {
    renderGroup({})
    await screen.findByText('entry')

    expect(screen.queryByText('Colors')).not.toBeInTheDocument()
  })
})
