'use client'

import { useContext, type ReactNode } from 'react'
import { type TCodeBlockElement, NodeApi } from 'platejs'
import { PlateElement, type PlateElementProps } from 'platejs/react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/chat-code-block-node.tsx
import { cn } from '@/lib/styling/class-names'
import { CODE_SYNTAX_THEME } from '@/components/ui/code-block/code-block-element'
import { extensionAttachmentRef, parseAttachmentLang } from './attachment-lang'
import { TextAttachmentPill } from './text-attachment-pill'
import { BlockRendererFrame } from '@/features/agent/composer/slot/block-renderer-frame'
import { ExtensionAttachmentChip } from '@/features/agent/composer/slot/extension-attachment-chip'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { DiagramBlock } from './diagram-block'
import { DIAGRAM_TARGET, type DiagramTarget } from './diagram-target'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/stream/streaming-fence'
import type { SlotBlockRenderer } from '@/sdk/slot/feed/slot-block-renderer'
import { DIAGRAM_FENCE, type DiagramFence } from '@/features/agent/transcript/plate/message/diagram-fence'
=======
import { cn } from '@/lib/styling/class-names'
import { CODE_SYNTAX_THEME } from '@/components/ui/code-block/code-block-element'
import { extensionAttachmentRef, parseAttachmentLang } from '@/features/agent/composer/plate/attachments/attachment-lang'
import { TextAttachmentPill } from '@/features/agent/composer/plate/attachments/file/text-attachment-pill'
import { BlockRendererFrame } from '@/features/agent/composer/slot/block-renderer-frame'
import { ExtensionAttachmentChip } from '@/features/agent/composer/slot/extension-attachment-chip'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { DiagramBlock } from '@/features/agent/composer/plate/attachments/code/diagram-block'
import { DIAGRAM_TARGET, type DiagramTarget } from '@/features/agent/composer/plate/attachments/code/diagram-target'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/stream/streaming-fence'
import type { SlotBlockRenderer } from '@/sdk/slot/feed/slot-block-renderer'
import { DIAGRAM_FENCE, type DiagramFence } from '@/features/agent/transcript/plate/message/diagram-fence'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/code/chat-code-block-node.tsx

type CodeBlockProps = PlateElementProps<TCodeBlockElement>

interface DiagramRoute {
  kind: DiagramFence
  target: DiagramTarget
}

function codeBlockSource(element: TCodeBlockElement): string {
  return element.children.map((line) => NodeApi.string(line)).join('\n')
}

function codeBodyOf(props: CodeBlockProps): ReactNode {
  return (
    <pre
      className={cn(
        'overflow-x-auto rounded-md bg-muted/60 p-3 font-mono text-xs leading-relaxed [tab-size:2]',
        CODE_SYNTAX_THEME,
      )}
    >
      <code>{props.children}</code>
    </pre>
  )
}

function previewOf(props: CodeBlockProps, renderer: SlotBlockRenderer | undefined): ReactNode {
  const { element } = props
  if (renderer) return <BlockRendererFrame renderer={renderer} />
  if (parseAttachmentLang(element.lang)?.kind === 'text-attachment') {
    return <TextAttachmentPill text={codeBlockSource(element)} />
  }
  const ref = extensionAttachmentRef(element.lang)
  return ref && <ExtensionAttachmentChip typeId={ref.typeId} />
}

export function useCodeBlockPreview(props: CodeBlockProps) {
  const lang = props.element.lang
  const renderer = useSlotFeed((state) => state.blockRenderers.find((item) => item.lang === lang))
  return { codeBody: codeBodyOf(props), preview: previewOf(props, renderer) }
}

function isLastTopLevelBlock(props: CodeBlockProps): boolean {
  const path = props.editor.api.findPath(props.element)
  return path?.length === 1 && path[0] === props.editor.children.length - 1
}

function openFenceHere(props: CodeBlockProps, open: DiagramFence | null): DiagramFence | null {
  const lang = props.element.lang ?? ''
  const [head = ''] = lang.split(':')
  if (!open || lang === '') return null
  if (!open.startsWith(head)) return null
  return isLastTopLevelBlock(props) ? open : null
}

function routeDiagram(props: CodeBlockProps): DiagramRoute | null {
  if (props.element.lang !== DIAGRAM_FENCE.mermaid) return null
  return { kind: DIAGRAM_FENCE.mermaid, target: DIAGRAM_TARGET.diagram }
}

export function useDiagramTarget(props: CodeBlockProps): DiagramRoute | null {
  const fence = useContext(StreamingFenceContext)
  if (!fence) return null
  const streaming = openFenceHere(props, fence.openFence)
  if (!streaming) return routeDiagram(props)
  return { kind: streaming, target: fence.live ? DIAGRAM_TARGET.skeleton : DIAGRAM_TARGET.code }
}

export function renderDiagram(props: CodeBlockProps, diagram: DiagramRoute): ReactNode {
  return (
    <PlateElement {...props}>
      <DiagramBlock
        kind={diagram.kind}
        target={diagram.target}
        source={codeBlockSource(props.element)}
        code={codeBodyOf(props)}
      />
    </PlateElement>
  )
}
