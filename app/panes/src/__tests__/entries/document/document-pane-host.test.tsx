import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { bufferSession } from '@/entries/buffer/buffer-session'
import { documentSession } from '@/entries/buffer/document-session'
import { DocumentPaneHost } from '@/entries/document/document-pane-host'
import { getActiveWorkspaceId } from '@/features/workspace/stores/registry/workspace-store-registry'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'
import {
  markProjectsSynced,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

afterEach(() => {
  cleanup()
  bufferSession.setState({ chatId: null, saved: null, active: false, readOnlyReason: null })
  documentSession.setState({ text: null })
  resetChatStore()
  resetEntities()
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

  function boundAfterItsThreadWent(saved: object, text: string | null) {
    const client = { editDocument: vi.fn(), showSource: vi.fn(), saveDocument: vi.fn() }
    bufferSession.setState({ chatId: 'gone', saved, active: true })
    documentSession.setState({ text })
    return render(<DocumentPaneHost client={client} />)
  }

  it.each([
    ['the rich view', { path: 'README.md' }],
    ['a Markdown preview', { path: 'README.md', preview: 'markdown' }],
  ])('shows the text when %s is bound after its thread is gone', async (_name, saved) => {
    markProjectsSynced()
    boundAfterItsThreadWent(saved, '# Unsaved words\n')
    expect(await screen.findByText('Unsaved words')).toBeTruthy()
  })

  it('shows an HTML preview bound after its thread is gone', () => {
    boundAfterItsThreadWent({ path: 'index.html', preview: 'html' }, '<h1>Hi</h1>')
    expect(screen.getByTitle('HTML Preview')).toBeTruthy()
  })

  it('draws nothing for a file whose text was never read', () => {
    const { container } = boundAfterItsThreadWent({ path: 'README.md' }, null)
    expect(container.textContent).toBe('')
  })

  it('takes the thread itself as the workspace, whatever the thread list says', () => {
    boundAfterItsThreadWent({ path: 'README.md' }, '# Words\n')
    expect(getActiveWorkspaceId()).toBe('gone')
  })
})
