import type { TabListScope } from '../search/tab-list-scope'
import type { ThemeMode } from './theme-mode'
import type { CoreFeaturesState } from '@/features/settings/types/state/core-features-state'
import type { BuildChannel } from '@/lib/build/build-channel'
import type { SearchEngine } from '@/features/browser/lib/address/search-engine'

type RenderWhitespaceMode = 'none' | 'boundary' | 'trailing' | 'all'

export interface Settings {
  autoSave: boolean
  sidebarPosition: 'left' | 'right'
  sidebarFollowsFocus: boolean
  tabListScope: TabListScope
  fontFamily: string
  fontSize: number
  markdownFontSize: number
  editorLineHeight: number
  tabSize: number
  wordWrap: boolean
  lineNumbers: boolean
  renderWhitespace: RenderWhitespaceMode
  renderIndentGuides: boolean
  semanticHighlighting: boolean
  highlightOccurrences: boolean
  terminalFontFamily: string
  terminalFontSize: number
  terminalLineHeight: number
  terminalLetterSpacing: number
  terminalScrollback: number
  terminalCursorStyle: 'block' | 'underline' | 'bar'
  terminalCursorBlink: boolean
  terminalCursorWidth: number
  browserHomepage: string
  browserSearchEngine: SearchEngine
  browserCustomSearchUrl: string
  browserZoom: number
  uiFontFamily: string
  uiFontSize: number
  headingFontFamily: string
  chatIsDefaultPresentation: boolean
  chatSplitPresentationEnabled: boolean
  theme: string
  iconTheme: string
  themeMode: ThemeMode
  syncSystemTheme: boolean
  autoThemeLight: string
  autoThemeDark: string
  windowTransparency: boolean
  sidebarWidth: number
  formatOnSave: boolean
  autoCompletion: boolean
  parameterHints: boolean
  coreFeatures: CoreFeaturesState
  buildReadout: boolean
  buildBadgeOverride: 'auto' | 'off' | BuildChannel
  maxOpenTabs: number
  fileTreeIndentSize: number
  compactFoldersInFileTree: boolean
  fileTreeDensity: 'compact' | 'default' | 'comfortable'
  showHiddenFilesInFileTree: boolean
  showGitignoredFilesInFileTree: boolean
  hiddenFilePatterns: string[]
  hiddenDirectoryPatterns: string[]
  diffViewMode: 'split' | 'unified'
}
