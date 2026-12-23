import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ThreadSignpost } from '@/features/agent/composer/signpost/thread-signpost'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import type { Problem } from '@/lib/errors/problem/problem'

const BROKE: Problem = { code: 'internal', message: 'The worktree could not be made' }
const APPROVAL: Problem = { code: 'needs_approval', message: 'needs approval', extension: 'git' }

afterEach(() => useSlotFeed.setState({ runCommand: undefined }))

function renderFailed(error: Problem | undefined) {
  const retry = vi.fn()
  const remove = vi.fn()
  render(<ThreadSignpost lifecycle={{ state: 'failed', error, retry, remove }} />)
  return { retry, remove }
}

describe('ThreadSignpost', () => {
  it('says a pending thread is preparing, with a spinner and no buttons', () => {
    render(<ThreadSignpost lifecycle={{ state: 'pending' }} />)
    expect(screen.getByText('Preparing…')).toBeInTheDocument()
    expect(screen.getByRole('status', { name: 'Loading' })).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('gives the reason and hands Retry and Delete to its owner', () => {
    const { retry, remove } = renderFailed(BROKE)
    expect(screen.getByText(BROKE.message)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    fireEvent.click(screen.getByRole('button', { name: 'Delete' }))
    expect(retry).toHaveBeenCalledTimes(1)
    expect(remove).toHaveBeenCalledTimes(1)
  })

  it('still offers Retry and Delete when the daemon gave no reason', () => {
    renderFailed(undefined)
    expect(screen.getByText('This thread could not be created.')).toBeInTheDocument()
    expect(screen.getAllByRole('button')).toHaveLength(2)
  })

  it.each([
    {
      name: 'names the extension that needs approval and opens its settings',
      error: APPROVAL,
      client: true,
      shown: 'git needs approval in Settings › Extensions',
      commands: ['settings.extensions.git'],
    },
    {
      name: 'offers no settings button without a shell client',
      error: APPROVAL,
      client: false,
      shown: 'git needs approval in Settings › Extensions',
      commands: [],
    },
    {
      name: 'shows the message when no extension is named',
      error: { code: 'needs_approval', message: 'Approve it first' } satisfies Problem,
      client: true,
      shown: 'Approve it first',
      commands: [],
    },
  ])('$name', ({ error, client, shown, commands }) => {
    const runCommand = vi.fn()
    if (client) useSlotFeed.setState({ runCommand })
    renderFailed(error)
    expect(screen.getByText(shown)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Delete' })).toBeInTheDocument()
    const settings = screen.queryByRole('button', { name: 'Open settings' })
    expect(settings !== null).toBe(commands.length > 0)
    if (settings) fireEvent.click(settings)
    expect(runCommand.mock.calls.flat()).toEqual(commands)
  })
})
