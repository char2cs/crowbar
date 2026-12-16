import type { BrowserContent } from './browser-content'
import type { EditorContent } from './editor-content'
import type { PaneContent } from './pane-content'
import type { TerminalContent } from './terminal-content'

export type RegisteredContent = Exclude<
  PaneContent,
  EditorContent | TerminalContent | BrowserContent
>
