import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { bufferSession } from '@/entries/buffer/buffer-session'
import { documentSession } from '@/entries/buffer/document-session'
import { DocumentPaneHost } from '@/entries/document/document-pane-host'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

afterEach(() => {
  cleanup()
  bufferSession.setState({ chatId: null, saved: null, active: false, readOnlyReason: null })
  documentSession.setState({ text: null })
  resetChatStore()
})

const TOGGLE = { name: 'View markdown source' }

function shown(saved: object, text: string) {
  const client = { editDocument: vi.fn(), showSource: vi.fn(), saveDocument: vi.fn() }
  writeChat({ id: 'c1', workspaceId: 'ws1' })
  bufferSession.setState({ chatId: 'c1', saved, active: true })
  documentSession.setState({ text })
  render(<DocumentPaneHost client={client} />)
}

describe('DocumentPaneHost', () => {
  it.each([
    ['the rich view, with its source toggle', { path: 'README.md' }, true],
    ['a Markdown preview, read-only', { path: 'README.md', preview: 'markdown' }, false],
  ])('shows the text the shell owns in %s', async (_name, saved, toggles) => {
    shown(saved, '# Hello\n\nworld\n')
    expect(await screen.findByText('Hello')).toBeTruthy()
    expect(screen.queryByRole('button', TOGGLE) !== null).toBe(toggles)
  })

  it('renders an HTML preview in its sandboxed frame', () => {
    shown({ path: 'site/index.html', preview: 'html' }, '<h1>Hi</h1>')
    expect(screen.getByTitle('HTML Preview').getAttribute('sandbox')).toContain('allow-scripts')
  })

  it.each([
    ['the rich view', { path: 'README.md' }],
    ['a Markdown preview', { path: 'README.md', preview: 'markdown' }],
  ])('keeps %s on screen, as it was, when its thread leaves', async (_name, saved) => {
    shown(saved, '# Hello\n')
    const heading = await screen.findByText('Hello')
    act(() => resetChatStore())
    expect(screen.getByText('Hello')).toBe(heading)
    const textbox = heading.closest('[contenteditable]')
    expect(textbox?.getAttribute('contenteditable') ?? 'true').toBe('true')
  })
})
