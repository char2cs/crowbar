import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { DraftActions } from '@/features/agent/composer/attach/add/draft-actions'
import { OFFLINE_SEND_REASON } from '@/features/agent/composer/draft/composer-state'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import * as status from '@/features/hosts/lib/probe/host-status'

function draw() {
  const attached = deferred<void>()
  const onAttach = vi.fn(() => attached.promise)
  const onSend = vi.fn()
  const actions = { onAttach, onSend }
  render(<DraftActions hostId={LOCAL_HOST.id} sending={false} hasContent {...actions} />)
  return { ...actions, attached }
}

beforeEach(() => setDevice('phone'))
afterEach(() => {
  leaveSheetShell()
  vi.restoreAllMocks()
  useConnectionStore.setState(useConnectionStore.getInitialState(), true)
})

describe('DraftActions', () => {
  it('asks the shell what to add, and holds the sheet until its files are taken', async () => {
    const shell = enterSheetShell('add')
    const { onAttach, attached } = draw()
    fireEvent.click(screen.getByRole('button', { name: 'Attach' }))
    expect(shell.wishOf('add').sources.map(({ id }) => id)).toEqual(['photos', 'camera', 'files'])

    const picked = { name: 'shot.png', path: '/tmp/shot.png', mime: 'image/png', bytes: 10 }
    await shell.answer({ kind: 'addFiles', files: [picked] })

    const kept = { name: 'shot.png', path: '/tmp/shot.png', size: 10 }
    expect(onAttach).toHaveBeenCalledExactlyOnceWith([kept])
    expect(shell.last.isOpen).toBe(true)
    await act(async () => attached.resolve())
    expect(shell.last.isOpen).toBe(false)
  })

  it('opens the files of the browser when no shell draws the sheet', () => {
    const open = vi.spyOn(HTMLInputElement.prototype, 'click').mockReturnValue()
    draw()
    fireEvent.click(screen.getByRole('button', { name: 'Attach' }))
    expect(open).toHaveBeenCalledOnce()
  })

  it.each([
    { host: 'up' as const, sent: 1 },
    { host: 'down' as const, sent: 0 },
  ])('sends $sent times while the host is $host, and says why not', ({ host, sent }) => {
    vi.spyOn(status, 'hostStatusOf').mockReturnValue(host)
    const { onSend } = draw()
    fireEvent.click(screen.getByRole('button', { name: 'Start thread' }))
    expect(onSend).toHaveBeenCalledTimes(sent)
    expect(screen.queryAllByText(OFFLINE_SEND_REASON)).toHaveLength(1 - sent)
  })
})
