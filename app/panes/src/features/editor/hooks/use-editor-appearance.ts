import { useEffect, useSyncExternalStore } from 'react'
import { editor as monacoEditor } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { themeRegistry } from '@/extensions/themes/theme-registry'
import { useSettingsStore } from '@/features/settings/store'
import { useZoomStore } from '@/features/window/stores/zoom-store'
import { defineMonacoTheme } from '../monaco/define-theme'
import { toMonacoLanguageId } from '../monaco/language'
import { getLanguageIdFromPath } from '../utils/language-id'
import { calculateLineHeight } from '../utils/lines'
import { IS_MOBILE } from '@/utils/platform'

const MIN_PHONE_FONT_SIZE = 16

type StandaloneEditor = Monaco.editor.IStandaloneCodeEditor

let rootColorVersion = 0
const rootColorListeners = new Set<() => void>()
let rootColorObserver: MutationObserver | null = null

function subscribeRootColors(listener: () => void): () => void {
  if (!rootColorObserver && typeof MutationObserver !== 'undefined') {
    rootColorObserver = new MutationObserver(() => {
      rootColorVersion++
      rootColorListeners.forEach((l) => l())
    })
    rootColorObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['class', 'style'],
    })
  }
  rootColorListeners.add(listener)
  return () => rootColorListeners.delete(listener)
}

function useRootColorVersion(): number {
  return useSyncExternalStore(
    subscribeRootColors,
    () => rootColorVersion,
    () => 0,
  )
}

export function useEditorTheme(editor: StandaloneEditor | null): void {
  const theme = useSettingsStore((s) => s.settings.theme)
  const rootColors = useRootColorVersion()
  useEffect(() => {
    if (!editor) return
    const apply = () => monacoEditor.setTheme(defineMonacoTheme(theme || 'crowbar-dark'))
    apply()
    const offRegistry = themeRegistry.onRegistryChange(apply)
    const offTheme = themeRegistry.onThemeChange(apply)
    return () => {
      offRegistry()
      offTheme()
    }
  }, [editor, theme, rootColors])
}

export interface EditorOptionInputs {
  readOnly: boolean
  scrollable: boolean
}

export function useEditorOptions(
  editor: StandaloneEditor | null,
  { readOnly, scrollable }: EditorOptionInputs,
): void {
  const baseFontSize = useSettingsStore((s) => s.settings.fontSize)
  const fontFamily = useSettingsStore((s) => s.settings.fontFamily)
  const lineHeightSetting = useSettingsStore((s) => s.settings.editorLineHeight)
  const tabSize = useSettingsStore((s) => s.settings.tabSize)
  const wordWrap = useSettingsStore((s) => s.settings.wordWrap)
  const lineNumbers = useSettingsStore((s) => s.settings.lineNumbers)
  const renderWhitespace = useSettingsStore((s) => s.settings.renderWhitespace)
  const renderIndentGuides = useSettingsStore((s) => s.settings.renderIndentGuides)
  const semanticHighlighting = useSettingsStore((s) => s.settings.semanticHighlighting)
  const highlightOccurrences = useSettingsStore((s) => s.settings.highlightOccurrences)
  const autoCompletion = useSettingsStore((s) => s.settings.autoCompletion)
  const parameterHints = useSettingsStore((s) => s.settings.parameterHints)
  const zoomLevel = useZoomStore.use.editorZoomLevel()

  const fontSize = IS_MOBILE
    ? Math.max(MIN_PHONE_FONT_SIZE, baseFontSize * zoomLevel)
    : baseFontSize * zoomLevel
  const lineHeight = calculateLineHeight(fontSize, lineHeightSetting)

  useEffect(() => {
    if (!editor) return
    editor.updateOptions({
      fontFamily,
      fontSize,
      lineHeight,
      tabSize,
      readOnly,
      domReadOnly: readOnly,
      lineNumbers: lineNumbers ? 'on' : 'off',
      renderWhitespace,
      wordWrap: wordWrap ? 'on' : 'off',
      guides: { indentation: renderIndentGuides, highlightActiveIndentation: renderIndentGuides },
      'semanticHighlighting.enabled': semanticHighlighting,
      occurrencesHighlight: highlightOccurrences ? 'singleFile' : 'off',
      quickSuggestions: autoCompletion,
      suggestOnTriggerCharacters: autoCompletion,
      parameterHints: { enabled: parameterHints },
      scrollbar: {
        vertical: scrollable ? 'auto' : 'hidden',
        horizontal: scrollable ? 'auto' : 'hidden',
      },
    })
  }, [
    editor,
    autoCompletion,
    fontFamily,
    fontSize,
    highlightOccurrences,
    lineHeight,
    lineNumbers,
    parameterHints,
    readOnly,
    renderIndentGuides,
    renderWhitespace,
    scrollable,
    semanticHighlighting,
    tabSize,
    wordWrap,
  ])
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
