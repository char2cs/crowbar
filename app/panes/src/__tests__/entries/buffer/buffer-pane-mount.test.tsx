import { afterEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import type { ReactNode } from 'react'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import { lifecycleDriver } from '../../__fixtures__/sdk/lifecycle-client'
import { bufferSession } from '@/entries/buffer/buffer-session'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { getUiFontScale } from '@/features/settings/lib/appearance/ui-font-size'

import { BufferPaneMount } from '@/entries/buffer/buffer-pane-mount'

function startedMount(host: ReactNode = null, container = document.createElement('div')) {
  const { client, deliver } = lifecycleDriver()
  new BufferPaneMount(container, client, host).start()
  return (
    event: LifecycleMessage['event'],
    params: Record<string, string> = {},
    state: unknown = null,
  ) => deliver({ paneId: 'p1', event, params, state })
}

afterEach(() => {
  bufferSession.setState({ chatId: null, saved: null, active: false, readOnlyReason: null })
})

describe('BufferPaneMount', () => {
  it('shows what the shell saved for the chat named by threadId and follows activation', () => {
    const send = startedMount()
    send('mount', { threadId: 't1', fileId: 'f1' }, { path: 'a.ts' })
    expect(bufferSession.getState()).toEqual({
      chatId: 't1',
      saved: { path: 'a.ts' },
      active: false,
      readOnlyReason: null,
    })
    send('activate')
    expect(bufferSession.getState().active).toBe(true)
    send('deactivate')
    expect(bufferSession.getState().active).toBe(false)
  })

  it('follows the reason the shell passes on activate and deactivate', () => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    send('activate', { threadId: 't1', readOnlyReason: 'Read-only: this branch is locked' })
    expect(bufferSession.getState().readOnlyReason).toBe('Read-only: this branch is locked')
    send('deactivate', { threadId: 't1' })
    expect(bufferSession.getState().readOnlyReason).toBeNull()
  })

  it.each(['park', 'destroy'] as const)('forgets the pane on %s', (event) => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    send(event)
    expect(bufferSession.getState().chatId).toBeNull()
  })

  it("sizes its text by the shell's UI font size, as develop's app shell does", async () => {
    const send = startedMount()
    send('mount', { threadId: 't1' })
    useSettingsStore.setState((s) => ({ settings: { ...s.settings, uiFontSize: 17 } }))

    await vi.waitFor(() =>
      expect(document.documentElement.style.getPropertyValue('--app-ui-scale')).toBe(
        `${getUiFontScale(17)}`,
      ),
    )
  })

  it('refuses a mount without a threadId', () => {
    const send = startedMount()
    expect(() => send('mount')).toThrow(/threadId/)
  })

  it('a pane whose view throws shows its own fallback and comes back on retry', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => {
      vi.restoreAllMocks()
    })
    const broken = { now: true }
    function View() {
      if (broken.now) throw new Error('view failed')
      return <p>the buffer</p>
    }
    const container = document.createElement('div')
    const send = startedMount(<View />, container)
    send('mount', { threadId: 't1' })

    const retry = await vi.waitFor(() => {
      const button = [...container.querySelectorAll('button')].find(
        (b) => b.textContent === 'Try again',
      )
      if (!button) throw new Error('no fallback yet')
      return button
    })
    broken.now = false
    retry.click()

    await vi.waitFor(() => expect(container.textContent).toContain('the buffer'))
    send('destroy')
  })
})
