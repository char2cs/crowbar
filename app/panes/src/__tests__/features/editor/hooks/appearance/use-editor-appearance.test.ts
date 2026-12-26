import { renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type * as Monaco from 'monaco-editor'
import { editor as monacoEditor } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

vi.mock('monaco-editor/esm/vs/editor/editor.api.js', () => ({ editor: { setTheme: vi.fn() } }))
const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

vi.mock('@/features/editor/monaco/theme/define-theme', () => ({
  defineMonacoTheme: () => 'themed',
}))

const { useThemeVersion } = await import('@/features/editor/palette/use-theme-version')
const { useEditorOptions, useEditorTheme } =
  await import('@/features/editor/hooks/appearance/use-editor-appearance')

const fakeEditor = () => {
  const updateOptions = vi.fn()
  return {
    editor: { updateOptions } as unknown as Monaco.editor.IStandaloneCodeEditor,
    updateOptions,
  }
}

afterEach(() => {
  platform.mobile = false
})

describe('useEditorOptions', () => {
  it.each([
    { name: 'uses the settings font size', mobile: false, fontSize: 13 },
    { name: 'never goes under 16px on the phone', mobile: true, fontSize: 16 },
  ])('$name', ({ mobile, fontSize }) => {
    platform.mobile = mobile
    useSettingsStore.setState((s) => {
      s.settings.fontSize = 13
    })
    const { editor, updateOptions } = fakeEditor()
    renderHook(() => useEditorOptions(editor, { readOnly: false, scrollable: true }))
    expect(updateOptions).toHaveBeenCalledWith(expect.objectContaining({ fontSize }))
  })
})

describe('useEditorTheme', () => {
  it('watches the root element through the theme version alone', () => {
    const observe = vi.spyOn(MutationObserver.prototype, 'observe')
    const version = renderHook(() => useThemeVersion())
    const theme = renderHook(() => useEditorTheme(fakeEditor().editor))

    expect(observe.mock.calls.filter(([node]) => node === document.documentElement)).toHaveLength(1)

    observe.mockRestore()
    theme.unmount()
    version.unmount()
  })

  it('redefines the theme when the shell hands the page new colours', async () => {
    const { editor } = fakeEditor()
    const { unmount } = renderHook(() => useEditorTheme(editor))
    vi.mocked(monacoEditor.setTheme).mockClear()

    document.documentElement.style.setProperty('--editor-selection', '#11223333')

    await waitFor(() => expect(monacoEditor.setTheme).toHaveBeenCalledWith('themed'))
    unmount()
    document.documentElement.style.removeProperty('--editor-selection')
  })
})
