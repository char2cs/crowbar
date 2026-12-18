import { lazy, type ReactNode } from 'react'
import type { RegisteredContent } from '../../types/view/registered-content'
import { NewTabView } from '../content/new-tab-view'

const MarkdownPreview = lazy(() =>
  import('@/features/editor/markdown/markdown-preview').then((m) => ({
    default: m.MarkdownPreview,
  })),
)
const HtmlPreview = lazy(() =>
  import('@/features/editor/components/html/html-preview').then((m) => ({
    default: m.HtmlPreview,
  })),
)

interface SurfaceContext {
  isActivePane: boolean
  paneId: string
  wsId: string | null
}

type Renderers = {
  [K in RegisteredContent['type']]: (
    content: Extract<RegisteredContent, { type: K }>,
    ctx: SurfaceContext,
  ) => ReactNode
}

const RENDERERS: Renderers = {
  markdownPreview: (c) => <MarkdownPreview bufferId={c.id} />,
  htmlPreview: (c) => <HtmlPreview bufferId={c.id} />,
  newTabPage: (c, { paneId, wsId }) => (
    <NewTabView paneId={paneId} wsId={wsId} replaceTabId={c.id} />
  ),
}

export function renderPaneContent(content: RegisteredContent, ctx: SurfaceContext): ReactNode {
  const render = RENDERERS[content.type] as (c: RegisteredContent, x: SurfaceContext) => ReactNode
  return render(content, ctx)
}
