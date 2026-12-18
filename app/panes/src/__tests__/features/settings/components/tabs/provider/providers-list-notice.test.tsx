import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ProvidersListNotice } from '@/features/settings/components/tabs/provider/providers-list-notice'

describe('ProvidersListNotice', () => {
  it.each([
    ['loading', 'Loading agents…'],
    ['failed', /could not load the agent list/],
    ['ready', 'No agents available.'],
    ['idle', 'No agents available.'],
  ] as const)('shows the %s notice', (status, text) => {
    render(<ProvidersListNotice status={status} />)

    expect(screen.getByText(text)).toBeInTheDocument()
  })

  it('offers a retry only when it can and the list failed', async () => {
    const onRetry = vi.fn()
    render(<ProvidersListNotice status="failed" onRetry={onRetry} />)

    await userEvent.click(screen.getByRole('button', { name: 'Retry' }))

    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it('has no retry button without a handler', () => {
    render(<ProvidersListNotice status="failed" />)

    expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull()
  })
})
