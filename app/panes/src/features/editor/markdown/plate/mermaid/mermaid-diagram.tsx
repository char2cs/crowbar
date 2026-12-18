import { useEffect, useId, useRef, useState, type Dispatch, type SetStateAction } from 'react'
import { useThemeVersion } from '@/features/editor/theme/use-theme-version'
import type { MermaidRenderState } from '@/features/editor/markdown/plate/mermaid/mermaid-render-state'
import { buildMermaidThemeVariables } from './mermaid-theme'

const RENDER_DEBOUNCE_MS = 400
const PENDING: MermaidRenderState = 'pending'

type MermaidModule = typeof import('mermaid')
type StateReporter = (state: MermaidRenderState) => void

class MermaidLoader {
  private promise: Promise<MermaidModule> | null = null

  load(): Promise<MermaidModule> {
    return (this.promise ??= import('mermaid'))
  }
}

const mermaidLoader = new MermaidLoader()

class RenderSinks {
  constructor(
    private readonly setSvg: Dispatch<SetStateAction<string | null>>,
    private readonly setError: Dispatch<SetStateAction<string | null>>,
    private readonly reporter: { current: StateReporter },
  ) {}

  reset(): void {
    this.setSvg(null)
    this.setError(null)
    this.reporter.current(PENDING)
  }

  pending(): void {
    this.reporter.current(PENDING)
  }

  showSvg(svg: string): void {
    this.setSvg(svg)
    this.setError(null)
    this.reporter.current('success')
  }

  showError(message: string): void {
    this.setSvg(null)
    this.setError(message)
    this.reporter.current('error')
  }
}

function mermaidConfig() {
  return {
    startOnLoad: false,
    securityLevel: 'strict' as const,
    suppressErrorRendering: true,
    theme: 'base' as const,
    themeVariables: buildMermaidThemeVariables(),
  }
}

async function drawDiagram(
  loading: Promise<MermaidModule>,
  job: { elementId: string; code: string; isStale: () => boolean },
  sinks: RenderSinks,
): Promise<void> {
  try {
    const { default: mermaid } = await loading
    if (job.isStale()) return
    mermaid.initialize(mermaidConfig())
    const { svg } = await mermaid.render(job.elementId, job.code)
    if (job.isStale()) return
    sinks.showSvg(svg)
  } catch (err) {
    if (job.isStale()) return
    sinks.showError(err instanceof Error ? err.message : String(err))
  }
}

function startRender(
  code: string,
  elementId: string,
  requestIdRef: { current: number },
  sinks: RenderSinks,
): () => void {
  const trimmed = code.trim()
  const requestId = ++requestIdRef.current
  if (!trimmed) {
    sinks.reset()
    return () => {}
  }

  sinks.pending()
  let cancelled = false
  const loading = mermaidLoader.load()
  const isStale = () => cancelled || requestIdRef.current !== requestId
  const job = { elementId, code: trimmed, isStale }
  const timer = setTimeout(() => void drawDiagram(loading, job, sinks), RENDER_DEBOUNCE_MS)
  return () => {
    cancelled = true
    clearTimeout(timer)
  }
}

interface MermaidDiagramProps {
  code: string
  onStateChange: StateReporter
}

export function MermaidDiagram({ code, onStateChange }: MermaidDiagramProps) {
  const reactId = useId()
  const elementId = `mermaid-diagram-${reactId.replace(/[^a-zA-Z0-9_-]/g, '')}`
  const themeVersion = useThemeVersion()
  const [svg, setSvg] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const requestIdRef = useRef(0)
  const onStateChangeRef = useRef(onStateChange)
  onStateChangeRef.current = onStateChange

  useEffect(
    () =>
      startRender(
        code,
        elementId,
        requestIdRef,
        new RenderSinks(setSvg, setError, onStateChangeRef),
      ),
    [code, elementId, themeVersion],
  )

  if (error) {
    return (
      <div className="rounded-sm border border-destructive/30 bg-destructive/5 p-3 text-xs text-destructive">
        <span className="font-medium">Couldn't render this diagram:</span> {error}
      </div>
    )
  }

  if (!svg) {
    return <div className="p-3 text-xs text-muted-foreground">Rendering diagram…</div>
  }

  return (
    <div
      className="mermaid-diagram flex justify-center overflow-auto [&_svg]:h-auto [&_svg]:max-w-full"
      dangerouslySetInnerHTML={{ __html: svg }}
    />
  )
}
