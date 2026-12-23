import { useEffect, useMemo, useSyncExternalStore } from 'react'
import { useShallow } from 'zustand/react/shallow'
import { editor as monacoEditor } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { themeRegistry } from '@/extensions/theme-registry'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useZoomStore } from '@/features/window/stores/viewport/zoom-store'
import { defineMonacoTheme } from '@/features/editor/monaco/theme/define-theme'
import { toMonacoLanguageId } from '@/features/editor/monaco/language/language'
import { getLanguageIdFromPath } from '@/features/editor/lib/grammar/language-id'
import { calculateLineHeight } from '@/features/editor/lib/monaco-api/line-height'
import { IS_MOBILE } from '@/lib/shell/platform'
import type { EditorOptionInputs } from '@/features/editor/hooks/appearance/editor-option-inputs'

const MIN_PHONE_FONT_SIZE = 16

type StandaloneEditor = Monaco.editor.IStandaloneCodeEditor

const UNDEFINED = 'undefined'
const OFF = 'off'
const SERVER_ROOT_COLOR_VERSION = 0

class RootColorStore {
  private version = 0
  private readonly listeners = new Set<() => void>()
  private observer: MutationObserver | null = null

  readonly subscribe = (listener: () => void): (() => void) => {
    this.observeRoot()
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  readonly getVersion = (): number => this.version

  private observeRoot(): void {
    if (this.observer || typeof MutationObserver === UNDEFINED) return
    this.observer = new MutationObserver(() => this.bump())
    this.observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['class', 'style'],
    })
  }

  private bump(): void {
    this.version++
    this.listeners.forEach((l) => l())
  }
}

const rootColors = new RootColorStore()

function useRootColorVersion(): number {
  return useSyncExternalStore(
    rootColors.subscribe,
    rootColors.getVersion,
    () => SERVER_ROOT_COLOR_VERSION,
  )
}

function followThemeChanges(apply: () => void): () => void {
  const offRegistry = themeRegistry.onRegistryChange(apply)
  const offTheme = themeRegistry.onThemeChange(apply)
  return () => {
    offRegistry()
    offTheme()
  }
}

export function useEditorTheme(editor: StandaloneEditor | null): void {
  const theme = useSettingsStore((s) => s.settings.theme)
  const rootColors = useRootColorVersion()
  useEffect(() => {
    if (!editor) return
    const apply = () => monacoEditor.setTheme(defineMonacoTheme(theme || 'crowbar-dark'))
    apply()
    return followThemeChanges(apply)
  }, [editor, theme, rootColors])
}

function useEditorSettingValues() {
  return useSettingsStore(
    useShallow((s) => ({
      baseFontSize: s.settings.fontSize,
      fontFamily: s.settings.fontFamily,
      lineHeightSetting: s.settings.editorLineHeight,
      tabSize: s.settings.tabSize,
      wordWrap: s.settings.wordWrap,
      lineNumbers: s.settings.lineNumbers,
      renderWhitespace: s.settings.renderWhitespace,
      renderIndentGuides: s.settings.renderIndentGuides,
      semanticHighlighting: s.settings.semanticHighlighting,
      highlightOccurrences: s.settings.highlightOccurrences,
      autoCompletion: s.settings.autoCompletion,
      parameterHints: s.settings.parameterHints,
    })),
  )
}

type EditorSettingValues = ReturnType<typeof useEditorSettingValues>

interface ResolvedEditorOptions extends EditorOptionInputs {
  fontSize: number
  lineHeight: number
}

function scaledFontSize(baseFontSize: number, zoomLevel: number): number {
  const scaled = baseFontSize * zoomLevel
  return IS_MOBILE ? Math.max(MIN_PHONE_FONT_SIZE, scaled) : scaled
}

function buildEditorOptions(
  values: EditorSettingValues,
  resolved: ResolvedEditorOptions,
): Monaco.editor.IEditorOptions & Monaco.editor.IGlobalEditorOptions {
  const { readOnly, scrollable, fontSize, lineHeight } = resolved
  const indentGuides = values.renderIndentGuides
  const scrollbarVisibility = scrollable ? 'auto' : 'hidden'
  return {
    fontFamily: values.fontFamily,
    fontSize,
    lineHeight,
    tabSize: values.tabSize,
    readOnly,
    domReadOnly: readOnly,
    lineNumbers: values.lineNumbers ? 'on' : OFF,
    renderWhitespace: values.renderWhitespace,
    wordWrap: values.wordWrap ? 'on' : OFF,
    guides: { indentation: indentGuides, highlightActiveIndentation: indentGuides },
    'semanticHighlighting.enabled': values.semanticHighlighting,
    occurrencesHighlight: values.highlightOccurrences ? 'singleFile' : OFF,
    quickSuggestions: values.autoCompletion,
    suggestOnTriggerCharacters: values.autoCompletion,
    parameterHints: { enabled: values.parameterHints },
    scrollbar: { vertical: scrollbarVisibility, horizontal: scrollbarVisibility },
  }
}

export function useEditorOptions(
  editor: StandaloneEditor | null,
  { readOnly, scrollable }: EditorOptionInputs,
): void {
  const values = useEditorSettingValues()
  const zoomLevel = useZoomStore.use.editorZoomLevel()
  const fontSize = scaledFontSize(values.baseFontSize, zoomLevel)
  const lineHeight = calculateLineHeight(fontSize, values.lineHeightSetting)
  const options = useMemo(
    () => buildEditorOptions(values, { readOnly, scrollable, fontSize, lineHeight }),
    [values, readOnly, scrollable, fontSize, lineHeight],
  )

  useEffect(() => {
    editor?.updateOptions(options)
  }, [editor, options])
}

export function useModelOptions(
  model: Monaco.editor.ITextModel | null,
  filePath: string,
  languageOverride: string | undefined,
): void {
  const tabSize = useSettingsStore((s) => s.settings.tabSize)
  const monacoLanguageId = toMonacoLanguageId(languageOverride ?? getLanguageIdFromPath(filePath))
  useEffect(() => {
    if (!model || model.isDisposed()) return
    monacoEditor.setModelLanguage(model, monacoLanguageId)
    model.updateOptions({ tabSize, insertSpaces: true })
  }, [model, monacoLanguageId, tabSize])
}
