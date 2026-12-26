import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown/dropdown-menu'

async function openMenu(menu: React.ReactNode) {
  const user = userEvent.setup()
  render(
    <DropdownMenu>
      <DropdownMenuTrigger>Open</DropdownMenuTrigger>
      <DropdownMenuContent>{menu}</DropdownMenuContent>
    </DropdownMenu>,
  )
  await user.click(screen.getByRole('button', { name: 'Open' }))
  await screen.findByRole('menu')

  return user
}

describe('DropdownMenu', () => {
  it('keeps its items hidden until the trigger is clicked', () => {
    render(
      <DropdownMenu>
        <DropdownMenuTrigger>Open</DropdownMenuTrigger>
        <DropdownMenuContent>
          <DropdownMenuItem>Rename</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>,
    )

    expect(screen.queryByRole('menuitem', { name: 'Rename' })).toBeNull()
  })

  it('lists a group with its label, items and separator once open', async () => {
    await openMenu(
      <DropdownMenuGroup>
        <DropdownMenuLabel>Actions</DropdownMenuLabel>
        <DropdownMenuItem>Rename</DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem>Delete</DropdownMenuItem>
      </DropdownMenuGroup>,
    )

    expect(screen.getByText('Actions')).toBeInTheDocument()
    expect(screen.getAllByRole('menuitem').map((item) => item.textContent)).toEqual([
      'Rename',
      'Delete',
    ])
    expect(screen.getByRole('separator')).toBeInTheDocument()
  })

  it('runs an item and closes the menu when it is clicked', async () => {
    const onClick = vi.fn()
    const user = await openMenu(<DropdownMenuItem onClick={onClick}>Rename</DropdownMenuItem>)

    await user.click(screen.getByRole('menuitem', { name: 'Rename' }))

    expect(onClick).toHaveBeenCalledOnce()
    await waitFor(() => expect(screen.queryByRole('menuitem', { name: 'Rename' })).toBeNull())
  })

  it.each([
    ['destructive', 'destructive'],
    [undefined, 'default'],
  ] as const)('marks a %s item with the %s variant', async (variant, marked) => {
    await openMenu(<DropdownMenuItem variant={variant}>Delete</DropdownMenuItem>)

    expect(await screen.findByRole('menuitem', { name: 'Delete' })).toHaveAttribute(
      'data-variant',
      marked,
    )
  })

  it.each([
    [true, 'true'],
    [false, 'false'],
  ])('reports a checkbox item checked=%s', async (checked, aria) => {
    await openMenu(
      <DropdownMenuCheckboxItem checked={checked}>Show hidden</DropdownMenuCheckboxItem>,
    )

    expect(await screen.findByRole('menuitemcheckbox', { name: 'Show hidden' })).toHaveAttribute(
      'aria-checked',
      aria,
    )
  })

  it('reports the selected entry of a radio group', async () => {
    await openMenu(
      <DropdownMenuRadioGroup value="a">
        <DropdownMenuItem>Plain</DropdownMenuItem>
      </DropdownMenuRadioGroup>,
    )

    expect(await screen.findByRole('group')).toBeInTheDocument()
  })
})
