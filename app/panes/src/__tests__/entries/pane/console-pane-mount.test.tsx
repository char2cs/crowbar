import { afterEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import { useConsoleStore } from '@/features/console/stores/console-store'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import { lifecycleDriver } from '../../__fixtures__/sdk/lifecycle-client'

const stream = vi.hoisted(() => ({ opened: 0, closed: 0 }))

vi.mock('@/features/console/lib/controller/controller', () => ({
  createConsoleController: () => {
    stream.opened += 1
    return { dispose: () => void (stream.closed += 1) }
  },
}))
const view = vi.hoisted(() => ({ broken: false }))
vi.mock('@/entries/pane/console-pane', () => ({
  ConsolePane: () => {
    if (view.broken) throw new Error('console view failed')
    return <p>the log</p>
  },
}))

const { ConsolePaneMount } = await import('@/entries/pane/console-pane-mount')

function startedMount(container = document.createElement('div')) {
  const { client, deliver } = lifecycleDriver()
  new ConsolePaneMount(container, client).start()
  return (event: LifecycleMessage['event']) =>
    deliver({ paneId: 'p1', event, params: {}, state: null })
}

afterEach(() => {
  stream.opened = 0
  stream.closed = 0
  useConsoleStore.setState({ open: false })
})

describe('ConsolePaneMount', () => {
  it('keeps the log stream open exactly while the pane is mounted', () => {
    const send = startedMount()
    send('mount')
    expect(useConsoleStore.getState().open).toBe(true)
    expect(stream.opened).toBe(1)
    send('destroy')
    expect(useConsoleStore.getState().open).toBe(false)
    expect(stream.closed).toBe(1)
  })

  it('a console whose view throws shows its own fallback and comes back on retry', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => {
      vi.restoreAllMocks()
    })
    view.broken = true
    const container = document.createElement('div')
    const send = startedMount(container)
    send('mount')

    const retry = await vi.waitFor(() => {
      const button = [...container.querySelectorAll('button')].find(
        (b) => b.textContent === 'Try again',
      )
      if (!button) throw new Error('no fallback yet')
      return button
    })
    view.broken = false
    retry.click()

    await vi.waitFor(() => expect(container.textContent).toContain('the log'))
    send('destroy')
  })
})
