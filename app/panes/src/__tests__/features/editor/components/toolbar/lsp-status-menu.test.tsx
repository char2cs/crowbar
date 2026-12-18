import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { client, report, documentText } = vi.hoisted(() => ({
  client: {
    status: vi.fn(),
    restart: vi.fn(),
    reopen: vi.fn(),
    onDocumentOpened: vi.fn(),
  },
  report: vi.fn(),
  documentText: vi.fn(),
}))
vi.mock('@/features/editor/lsp/client/lsp-client', () => ({
  LspClient: { getInstance: () => client },
}))
vi.mock('@/lib/errors/report', () => ({ report }))
vi.mock('@/features/editor/documents/model/document-text', () => ({ documentText }))

import { LspStatusMenu } from '@/features/editor/components/toolbar/lsp-status-menu'

let opened: (wsId: string, path: string) => void = () => {}

beforeEach(() => {
  vi.clearAllMocks()
  client.onDocumentOpened.mockImplementation((listener: typeof opened) => {
    opened = listener
    return () => {}
  })
})

async function openMenu() {
  render(<LspStatusMenu workspaceId="ws-1" path="src/a.ts" />)
  await userEvent.click(screen.getByRole('button', { name: 'Language server status' }))
}

describe('LspStatusMenu', () => {
  it.each([
    [{ state: 'running', command: 'tsserver' }, 'tsserver running'],
    [{ state: 'stopped', command: 'gopls' }, 'gopls not running'],
    [{ state: 'notInstalled', command: 'pyright' }, 'pyright not installed'],
    [{ state: 'notInstalled' }, 'Language server not installed'],
    [{ state: 'unsupported' }, 'No language server for this file type'],
    [null, 'Language server status unavailable'],
  ])('describes status %j as %s', async (status, title) => {
    client.status.mockResolvedValue(status)
    await openMenu()
    expect(await screen.findByText(title)).toBeInTheDocument()
    expect(client.status).toHaveBeenCalledWith('ws-1', 'src/a.ts')
  })

  it('shows unavailable when the status request fails', async () => {
    client.status.mockRejectedValue(new Error('down'))
    await openMenu()
    expect(await screen.findByText('Language server status unavailable')).toBeInTheDocument()
  })

  it('restarts a running server and shows the status it returns', async () => {
    client.status.mockResolvedValue({ state: 'running', command: 'tsserver' })
    client.restart.mockResolvedValue({ state: 'running', command: 'tsserver-2' })
    await openMenu()
    await screen.findByText('tsserver running')
    client.status.mockResolvedValue({ state: 'running', command: 'tsserver-2' })

    await userEvent.click(await screen.findByRole('button', { name: 'Restart' }))

    expect(client.restart).toHaveBeenCalledWith('ws-1', 'src/a.ts')
    expect(await screen.findByText('tsserver-2 running')).toBeInTheDocument()
  })

  it('starts a stopped server by reopening the document with its text and language', async () => {
    client.status.mockResolvedValue({ state: 'stopped', command: 'gopls' })
    client.reopen.mockResolvedValue(undefined)
    documentText.mockReturnValue('const a = 1')
    await openMenu()

    await userEvent.click(await screen.findByRole('button', { name: 'Start' }))

    expect(client.reopen).toHaveBeenCalledWith('ws-1', 'src/a.ts', 'const a = 1', 'typescript')
  })

  it('reports a failed action and enables the button again', async () => {
    const failure = new Error('crashed')
    client.status.mockResolvedValue({ state: 'running', command: 'tsserver' })
    client.restart.mockRejectedValue(failure)
    await openMenu()

    await userEvent.click(await screen.findByRole('button', { name: 'Restart' }))

    await waitFor(() =>
      expect(report).toHaveBeenCalledWith(failure, { action: 'Language server action failed' }),
    )
    expect(await screen.findByRole('button', { name: 'Restart' })).toBeEnabled()
  })

  it('refreshes the status when its document opens', async () => {
    client.status.mockResolvedValue({ state: 'stopped', command: 'gopls' })
    await openMenu()
    await screen.findByText('gopls not running')
    const calls = client.status.mock.calls.length
    client.status.mockResolvedValue({ state: 'running', command: 'gopls' })

    act(() => {
      opened('ws-other', 'src/a.ts')
      opened('ws-1', 'src/other.ts')
    })
    expect(client.status).toHaveBeenCalledTimes(calls)
    act(() => opened('ws-1', 'src/a.ts'))

    expect(await screen.findByText('gopls running')).toBeInTheDocument()
  })
})
