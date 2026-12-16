import type { BranchReviewContent } from '@/features/panes/types/branch-review-content'
import type { BrowserContent } from '@/features/panes/types/browser-content'
import type { EditorContent } from '@/features/panes/types/editor-content'
import type { HtmlPreviewContent } from '@/features/panes/types/html-preview-content'
import type { MarkdownPreviewContent } from '@/features/panes/types/markdown-preview-content'
import type { NewTabPageContent } from '@/features/panes/types/new-tab-page-content'
import type { OpenEditorTabSpec } from '@/features/panes/types/open-editor-tab-spec'
import type { PaneContent } from '@/features/panes/types/pane-content'
import type { TerminalContent } from '@/features/panes/types/terminal-content'
import { browserTabName } from '@/features/browser/lib/browser-tab-name'

const EDITOR = 'editor'
const TERMINAL = 'terminal'
const BROWSER = 'browser'
const BRANCH_REVIEW = 'branchReview'

type SpecOf<T extends OpenEditorTabSpec['type']> = Extract<OpenEditorTabSpec, { type: T }>
type PreviewSpec = SpecOf<'markdownPreview' | 'htmlPreview'>

const base = (id: string, workspaceId: string) => ({
  id,
  isPinned: false,
  isPreview: false,
  workspaceId,
})

function newEditor(spec: SpecOf<typeof EDITOR>, id: string, workspaceId: string): EditorContent {
  return {
    ...base(id, workspaceId),
    type: EDITOR,
    authority: spec.doc.authority,
    path: spec.doc.path,
    name: spec.name,
    isDirty: false,
    isVirtual: spec.isVirtual ?? false,
    language: spec.language,
    isPreview: spec.isPreview ?? false,
  }
}

function newBranchReview(
  spec: SpecOf<typeof BRANCH_REVIEW>,
  id: string,
  workspaceId: string,
): BranchReviewContent {
  return {
    ...base(id, workspaceId),
    type: BRANCH_REVIEW,
    wsId: spec.wsId,
    name: spec.name,
    path: `branch-review://${spec.wsId}`,
  }
}

function newTerminal(
  spec: SpecOf<typeof TERMINAL>,
  id: string,
  workspaceId: string,
  terminalCount: number,
): TerminalContent {
  const sessionId = spec.sessionId ?? `terminal-tab-${Date.now()}`
  return {
    ...base(id, workspaceId),
    type: TERMINAL,
    sessionId,
    path: spec.path ?? `terminal://${sessionId}`,
    name: spec.name ?? `Terminal ${terminalCount + 1}`,
    initialCommand: spec.command,
    workingDirectory: spec.workingDirectory,
  }
}

function newBrowser(spec: SpecOf<typeof BROWSER>, id: string, workspaceId: string): BrowserContent {
  return {
    ...base(id, workspaceId),
    type: BROWSER,
    url: spec.url ?? '',
    name: browserTabName(undefined, spec.url ?? ''),
    path: `browser://${id}`,
  }
}

function newTabPage(id: string, workspaceId: string): NewTabPageContent {
  return {
    ...base(id, workspaceId),
    type: 'newTabPage',
    name: 'New Tab',
    path: `new-tab://${id}`,
  }
}

function newPreview(
  spec: PreviewSpec,
  id: string,
  workspaceId: string,
): MarkdownPreviewContent | HtmlPreviewContent {
  return {
    ...base(id, workspaceId),
    type: spec.type,
    path: `${spec.source.path}:preview`,
    name: spec.name,
    content: spec.content,
    source: spec.source,
  }
}

export function newBuffer(
  spec: OpenEditorTabSpec,
  id: string,
  workspaceId: string,
  terminalCount: number,
): PaneContent {
  switch (spec.type) {
    case EDITOR:
      return newEditor(spec, id, workspaceId)
    case BRANCH_REVIEW:
      return newBranchReview(spec, id, workspaceId)
    case TERMINAL:
      return newTerminal(spec, id, workspaceId, terminalCount)
    case BROWSER:
      return newBrowser(spec, id, workspaceId)
    case 'newTabPage':
      return newTabPage(id, workspaceId)
    default:
      return newPreview(spec, id, workspaceId)
  }
}
