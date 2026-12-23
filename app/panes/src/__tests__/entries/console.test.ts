import { describe, expect, it, vi } from 'vitest'

const status = vi.hoisted(() => ({ startHostStatus: vi.fn(() => () => undefined) }))
vi.mock('@/features/hosts/lib/probe/host-status', () => status)
vi.mock('@/entries/pane/pane-boot', () => ({
  bootPane: () => ({
    client: { register: () => undefined },
    container: document.createElement('div'),
  }),
}))
vi.mock('@/entries/pane/console-pane-mount', () => ({
  ConsolePaneMount: class {
    start(): void {}
  },
}))

describe('the console pane entry', () => {
  it('greets the paired hosts its streams and calls reach', async () => {
    await import('@/entries/console')
    expect(status.startHostStatus).toHaveBeenCalledTimes(1)
  })
})
