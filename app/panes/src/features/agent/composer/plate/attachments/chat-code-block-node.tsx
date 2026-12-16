'use client'

import { useContext, type ReactNode } from 'react'
import { type TCodeBlockElement, NodeApi, PathApi } from 'platejs'
import { PlateElement, type PlateElementProps } from 'platejs/react'
import { cn } from '@/lib/utils'
import { CODE_SYNTAX_THEME } from '@/components/ui/code-syntax-theme'
import { parseAttachmentLang } from './attachment-lang'
import { parseExcalidrawScene, type ParsedExcalidrawScene } from './excalidraw-scene'
import { TextAttachmentPill } from './text-attachment-pill'
import { ExcalidrawPreview } from './excalidraw-preview'
import { DiagramBlock } from './diagram-block'
import { DIAGRAM_TARGET, type DiagramTarget } from './diagram-target'
import { StreamingFenceContext } from '@/features/agent/transcript/plate/streaming-fence'
import { DIAGRAM_FENCE, type DiagramFence } from '@/features/agent/transcript/plate/diagram-fence'

type CodeBlockProps = PlateElementProps<TCodeBlockElement>

interface DiagramRoute {
  kind: DiagramFence
  target: DiagramTarget
  scene?: ParsedExcalidrawScene
}

function codeBlockSource(element: TCodeBlockElement): string {
  return element.children.map((line) => NodeApi.string(line)).join('\n')
}

export function excalidrawSceneFromCodeBlock(
  element: TCodeBlockElement,
): ParsedExcalidrawScene | null {
  const parsed = parseAttachmentLang(element.lang)
  const excalidraw = DIAGRAM_FENCE.excalidraw
  if (parsed?.kind !== excalidraw && element.lang !== excalidraw) return null
  return parseExcalidrawScene(codeBlockSource(element))
}

function findFollowingImageRef(props: CodeBlockProps): string | undefined {
  const path = props.editor.api.findPath(props.element)
  if (!path) return undefined
  const node = props.editor.api.node(PathApi.next(path))?.[0] as
    { type?: string; url?: string } | undefined
  return node?.type === 'img' ? node.url : undefined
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

function previewOf(props: CodeBlockProps): ReactNode {
  const { element } = props
  if (parseAttachmentLang(element.lang)?.kind === 'text-attachment') {
    return <TextAttachmentPill text={codeBlockSource(element)} />
  }
  const scene = excalidrawSceneFromCodeBlock(element)
  if (!scene) return null
  return <ExcalidrawPreview scene={scene} pngRef={findFollowingImageRef(props)} />
}

export function resolveCodeBlockPreview(props: CodeBlockProps) {
  return { codeBody: codeBodyOf(props), preview: previewOf(props) }
}

function diagramKind(lang: string): DiagramFence | null {
  if (lang === DIAGRAM_FENCE.mermaid) return DIAGRAM_FENCE.mermaid
  const excalidraw = DIAGRAM_FENCE.excalidraw
  const isExcalidraw = lang === excalidraw || parseAttachmentLang(lang)?.kind === excalidraw
  return isExcalidraw ? excalidraw : null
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
  const kind = diagramKind(props.element.lang ?? '')
  if (!kind) return null
  if (kind === DIAGRAM_FENCE.mermaid) return { kind, target: DIAGRAM_TARGET.diagram }
  const scene = excalidrawSceneFromCodeBlock(props.element) ?? undefined
  return { kind, target: scene ? DIAGRAM_TARGET.diagram : DIAGRAM_TARGET.code, scene }
}

export function useDiagramTarget(props: CodeBlockProps): DiagramRoute | null {
  const fence = useContext(StreamingFenceContext)
  if (!fence) return null
  const streaming = openFenceHere(props, fence.openFence)
  if (!streaming) return routeDiagram(props)
  return { kind: streaming, target: fence.live ? DIAGRAM_TARGET.skeleton : DIAGRAM_TARGET.code }
}

export function renderDiagram(props: CodeBlockProps, diagram: DiagramRoute): ReactNode {
  const preview = diagram.scene && (
    <ExcalidrawPreview scene={diagram.scene} pngRef={findFollowingImageRef(props)} />
  )
  return (
    <PlateElement {...props}>
      <DiagramBlock
        kind={diagram.kind}
        target={diagram.target}
        source={codeBlockSource(props.element)}
        preview={preview}
        code={codeBodyOf(props)}
      />
    </PlateElement>
  )
}
