import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { Popover, PopoverContent } from '@/components/ui/popover'
import { PopoverTrigger } from '@/components/ui/popover-trigger'

it('keeps its content out of the page until opened', () => {
  render(
    <Popover>
      <PopoverTrigger>Open</PopoverTrigger>
      <PopoverContent>Details</PopoverContent>
    </Popover>,
  )
  await waitFor(() => expect(screen.queryByText('Details')).toBeNull())
})

it('shows its content after the trigger is clicked', async () => {
  render(
    <Popover>
      <PopoverTrigger>Open</PopoverTrigger>
      <PopoverContent>Details</PopoverContent>
    </Popover>,
  )
  await userEvent.click(screen.getByRole('button', { name: 'Open' }))
  expect(await screen.findByText('Details')).toBeVisible()
})

it.each([[true], [false]])('follows its open prop when it is %s', (open) => {
  render(
    <Popover open={open}>
      <PopoverContent>Details</PopoverContent>
    </Popover>,
  )
  expect(screen.queryByText('Details') !== null).toBe(open)
})

it('closes on Escape', async () => {
  render(
    <Popover defaultOpen>
      <PopoverContent>Details</PopoverContent>
    </Popover>,
  )
  await userEvent.keyboard('{Escape}')
  await waitFor(() => expect(screen.queryByText('Details')).toBeNull())
})
