import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

const { client, setSyntaxHighlightingFilePath } = vi.hoisted(() => ({
  client: { status: vi.fn(), onDocumentOpened: vi.fn(() => () => {}) },
  setSyntaxHighlightingFilePath: vi.fn(async () => {}),
}))
vi.mock('@/features/editor/lsp/lsp-client', () => ({
  LspClient: { getInstance: () => client },
}))
vi.mock('@/features/editor/lib/grammar/syntax-highlighting', () => ({
  setSyntaxHighlightingFilePath,
}))

import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { EditorStatusActions } from '@/features/editor/components/toolbar/editor-status-actions'
import { useEditorStateStore } from '@/features/editor/stores/state-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { workspaceRef } from '@/lib/api/document/documents'

function preferencesButton(): HTMLElement {
  return screen.getAllByRole('button').at(-1) as HTMLElement
}

function openEditor(path: string): string {
  return windowPaneStore
    .getState()
    .bufferActions.openContent({ type: 'editor', doc: workspaceRef('ws-1', path), name: path })
}

beforeEach(() => {
  vi.clearAllMocks()
  client.status.mockResolvedValue(null)
  resetWindowPaneStoreForTests()
  useEditorStateStore.setState({
    cursorPosition: { line: 4, column: 6, offset: 50 },
    selection: undefined,
    activeEditorViewKey: null,
  })
})

describe('EditorStatusActions', () => {
  it('shows the one-based cursor position and only the view menu without an editor', () => {
    render(<EditorStatusActions />)
    expect(screen.getByText('5:7')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Language server status' })).toBeNull()
    expect(screen.queryByText('Plain Text')).toBeNull()
  })

  it('shows the cached cursor of another view and the origin when nothing is cached', () => {
    const { actions } = useEditorStateStore.getState()
    actions.cacheViewStateForBuffer('other', {
      cursor: { line: 1, column: 2, offset: 9 },
      scrollTop: 0,
      scrollLeft: 0,
    })
    const { rerender } = render(<EditorStatusActions editorViewKey="other" />)
    expect(screen.getByText('2:3')).toBeInTheDocument()
    rerender(<EditorStatusActions editorViewKey="unknown" />)
    expect(screen.getByText('1:1')).toBeInTheDocument()
    actions.clearPositionCache()
  })

  it('shows the language of the active editor and the language server menu', async () => {
    const id = openEditor('src/a.ts')
    render(<EditorStatusActions bufferId={id} />)
    expect(screen.getByRole('button', { name: 'TypeScript' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Language server status' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'View markdown source' })).toBeNull()
  })

  it('offers the markdown view toggle for markdown files only', () => {
    const id = openEditor('docs/a.md')
    render(<EditorStatusActions bufferId={id} />)
    expect(screen.getByRole('button', { name: 'View markdown source' })).toBeInTheDocument()
  })

  it('follows the active tab of the active pane when no buffer is given', () => {
    openEditor('src/a.ts')
    render(<EditorStatusActions />)
    expect(screen.getByRole('button', { name: 'TypeScript' })).toBeInTheDocument()
  })

  it('filters languages by search, sets the override and refreshes highlighting', async () => {
    const id = openEditor('src/a.ts')
    render(<EditorStatusActions bufferId={id} />)
    await userEvent.click(screen.getByRole('button', { name: 'TypeScript' }))

    await userEvent.type(screen.getByRole('textbox', { name: 'Search languages' }), 'pytho')
    const options = screen.getAllByRole('option')
    expect(options.length).toBeGreaterThan(0)
    await userEvent.click(options[0] as HTMLElement)

    const buffer = windowPaneStore.getState().buffers.find((b) => b.id === id)
    expect(buffer).toMatchObject({ languageOverride: 'python' })
    expect(setSyntaxHighlightingFilePath).toHaveBeenCalledWith('src/a.ts')
    expect(await screen.findByRole('button', { name: 'Python' })).toBeInTheDocument()
  })

  it('says so when no language matches', async () => {
    const id = openEditor('src/a.ts')
    render(<EditorStatusActions bufferId={id} />)
    await userEvent.click(screen.getByRole('button', { name: 'TypeScript' }))
    await userEvent.type(screen.getByRole('textbox', { name: 'Search languages' }), 'zzzzzz')
    expect(screen.getByText('No languages found')).toBeInTheDocument()
  })

  it('keeps the language when the current one is picked again', async () => {
    const id = openEditor('src/a.ts')
    render(<EditorStatusActions bufferId={id} />)
    await userEvent.click(screen.getByRole('button', { name: 'TypeScript' }))
    await userEvent.click(screen.getByRole('option', { selected: true }))
    expect(setSyntaxHighlightingFilePath).not.toHaveBeenCalled()
  })

  it('closes the language search on Escape', async () => {
    const id = openEditor('src/a.ts')
    render(<EditorStatusActions bufferId={id} />)
    await userEvent.click(screen.getByRole('button', { name: 'TypeScript' }))
    await userEvent.type(screen.getByRole('textbox', { name: 'Search languages' }), '{Escape}')
    await waitFor(() =>
      expect(screen.queryByRole('textbox', { name: 'Search languages' })).toBeNull(),
    )
  })

  it.each([
    ['Word Wrap', 'wordWrap'],
    ['Line Numbers', 'lineNumbers'],
  ] as const)('toggles the %s setting from the preferences menu', async (label, key) => {
    const before = useSettingsStore.getState().settings[key]
    render(<EditorStatusActions />)
    await userEvent.click(preferencesButton())

    await userEvent.click(screen.getByText(label))

    expect(useSettingsStore.getState().settings[key]).toBe(!before)
  })

  it('toggles breadcrumbs in the core features', async () => {
    const before = useSettingsStore.getState().settings.coreFeatures.breadcrumbs
    render(<EditorStatusActions />)
    await userEvent.click(preferencesButton())
    await userEvent.click(screen.getByText('Breadcrumbs'))
    expect(useSettingsStore.getState().settings.coreFeatures.breadcrumbs).toBe(!before)
  })
})

it('takes a searched language name literally', async () => {
  render(<EditorStatusActions bufferId={openEditor('src/a.ts')} />)
  await userEvent.click(screen.getByRole('button', { name: 'TypeScript' }))
  expectLiteralText(screen.getByRole('textbox', { name: 'Search languages' }))
})
