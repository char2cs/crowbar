import { useLayoutEffect, useRef, useState, type ReactNode } from 'react'
import { Skeleton } from '@/components/ui/skeleton'
import {
  MermaidDiagram,
  type MermaidRenderState,
} from '@/features/editor/markdown/plate/mermaid-diagram'
import { DIAGRAM_FENCE, type DiagramFence } from '@/features/agent/transcript/plate/diagram-fence'
import { DIAGRAM_TARGET, type DiagramTarget } from './diagram-target'

interface DiagramBlockProps {
  kind: DiagramFence
  target: DiagramTarget
  source: string
  preview?: ReactNode
  code: ReactNode
}

const DIAGRAM_SKELETON_PX = 160
const GROW_OPTIONS = { duration: 220, easing: 'ease-out' }

const growFrames = (to: number) => [{ height: `${DIAGRAM_SKELETON_PX}px` }, { height: `${to}px` }]

function reducedMotion(): boolean {
  return window.matchMedia?.('(prefers-reduced-motion: reduce)').matches === true
}

function growFromSkeleton(el: HTMLElement) {
  if (reducedMotion() || typeof el.animate !== 'function') return
  el.animate(growFrames(el.getBoundingClientRect().height), GROW_OPTIONS)
}

function useGrowFromSkeleton(shown: DiagramTarget) {
  const ref = useRef<HTMLDivElement>(null)
  const previous = useRef(shown)
  useLayoutEffect(() => {
    const from = previous.current
    previous.current = shown
    const leftSkeleton = from === DIAGRAM_TARGET.skeleton && shown !== DIAGRAM_TARGET.skeleton
    if (leftSkeleton && ref.current) growFromSkeleton(ref.current)
  }, [shown])
  return ref
}

export function DiagramBlock({ kind, target, source, preview, code }: DiagramBlockProps) {
  const [rendered, setRendered] = useState(false)
  const mermaid = kind === DIAGRAM_FENCE.mermaid && target === DIAGRAM_TARGET.diagram
  const shown: DiagramTarget = mermaid && !rendered ? DIAGRAM_TARGET.skeleton : target
  const ref = useGrowFromSkeleton(shown)
  const skeleton = shown === DIAGRAM_TARGET.skeleton

  const onStateChange = (state: MermaidRenderState) => {
    if (state !== 'pending') setRendered(true)
  }

  return (
    <div ref={ref} className="chat-diagram-block my-2 overflow-hidden" data-state={shown}>
      {skeleton && (
        <Skeleton
          contentEditable={false}
          aria-label="Rendering diagram"
          style={{ height: DIAGRAM_SKELETON_PX }}
        />
      )}
      {mermaid && (
        <div contentEditable={false} className={skeleton ? 'hidden' : undefined}>
          <MermaidDiagram code={source} onStateChange={onStateChange} />
        </div>
      )}
      {!mermaid && shown === DIAGRAM_TARGET.diagram && (
        <div contentEditable={false} className="select-none">
          {preview}
        </div>
      )}
      <div className={shown === DIAGRAM_TARGET.code ? undefined : 'hidden'}>{code}</div>
    </div>
  )
}
