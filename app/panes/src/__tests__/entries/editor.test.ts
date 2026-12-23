import { describe, expect, it, vi } from 'vitest'

const status = vi.hoisted(() => ({ startHostStatus: vi.fn(() => () => undefined) }))
vi.mock('@/features/hosts/lib/probe/host-status', () => status)
vi.mock('@/entries/pane/pane-boot', () => ({
  bootPane: () => ({
    client: { register: () => undefined },
    container: document.createElement('div'),
  }),
}))
vi.mock('@/entries/buffer/buffer-pane-mount', () => ({
  BufferPaneMount: class {
    start(): void {}
  },
}))

describe('the editor pane entry', () => {
  it('greets the paired hosts its streams and calls reach', async () => {
    vi.doMock('@/entries/buffer/document-session', () => ({ followDocumentText: () => undefined }))
    vi.doMock('@/entries/document/document-pane-host', () => ({ DocumentPaneHost: () => null }))
    await import('@/entries/editor')
    expect(status.startHostStatus).toHaveBeenCalledTimes(1)
  })
})
