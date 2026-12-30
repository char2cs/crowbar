import type { EditorContent } from '../editor/editor-content'
import type { PaneContent } from '../content/pane-content'
import type { TerminalContent } from '../content/terminal-content'

export type RegisteredContent = Exclude<PaneContent, EditorContent | TerminalContent>
