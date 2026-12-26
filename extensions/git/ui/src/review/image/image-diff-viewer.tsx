import { Minus, Plus, MagnifyingGlassMinus, MagnifyingGlassPlus } from '@phosphor-icons/react'
import { useState } from 'react'
import { getFileStatus } from '@/review/file/summary/file-change-status'
import { getImgSrc } from './image-source'
import type { GitDiff } from '@/review/file/git-diff'
import { Button } from '@/review/control/button'

const ZOOM_STEP = 0.25

const MIN_ZOOM = 0.25

const MAX_ZOOM = 4

const PERCENT = 100

const ADDED = 'added'

const REMOVED = 'removed'

type PanelTone = typeof ADDED | typeof REMOVED

interface Panel {
  label: string
  tone: PanelTone
  src: string | undefined
  alt: string
}

interface ImageDiffViewerProps {
  diff: GitDiff
  fileName: string
}

function panelsOf(diff: GitDiff, fileName: string): Panel[] {
  const status = getFileStatus(diff)
  const oldSrc = getImgSrc(diff.old_blob_base64, diff.old_path ?? diff.file_path)
  const newSrc = getImgSrc(diff.new_blob_base64, diff.file_path)
  if (status === ADDED) return [{ label: 'New Image', tone: ADDED, src: newSrc, alt: fileName }]
  if (status === 'deleted') {
    return [{ label: 'Removed Image', tone: REMOVED, src: oldSrc, alt: fileName }]
  }
  const removed: Panel = {
    label: 'Removed',
    tone: REMOVED,
    src: oldSrc,
    alt: `${fileName} (old)`,
  }
  const added: Panel = { label: 'Added', tone: ADDED, src: newSrc, alt: `${fileName} (new)` }
  return [...(oldSrc ? [removed] : []), ...(newSrc ? [added] : [])]
}

function ImagePanel({ panel, zoom }: { panel: Panel; zoom: number }) {
  const Icon = panel.tone === REMOVED ? Minus : Plus
  return (
    <div className="rv-image-panel">
      <div className={`rv-image-label rv-image-label-${panel.tone}`}>
        <Icon />
        {panel.label}
      </div>
      <div className="rv-image-stage">
        {panel.src ? (
          <img
            src={panel.src}
            alt={panel.alt}
            style={{ transform: `scale(${zoom})`, transformOrigin: 'center' }}
          />
        ) : (
          <div className="rv-muted">No image</div>
        )}
      </div>
    </div>
  )
}

export function ImageDiffViewer({ diff, fileName }: ImageDiffViewerProps) {
  const [zoom, setZoom] = useState(1)
  return (
    <div className="rv-image-viewer">
      <div className="rv-image-zoom">
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Zoom out"
          tooltip="Zoom out"
          disabled={zoom <= MIN_ZOOM}
          onClick={() => setZoom((current) => Math.max(current - ZOOM_STEP, MIN_ZOOM))}
        >
          <MagnifyingGlassMinus />
        </Button>
        <span className="rv-zoom-level">{Math.round(zoom * PERCENT)}%</span>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Zoom in"
          tooltip="Zoom in"
          disabled={zoom >= MAX_ZOOM}
          onClick={() => setZoom((current) => Math.min(current + ZOOM_STEP, MAX_ZOOM))}
        >
          <MagnifyingGlassPlus />
        </Button>
      </div>
      <div className="rv-image-panels">
        {panelsOf(diff, fileName).map((panel) => (
          <ImagePanel key={panel.label} panel={panel} zoom={zoom} />
        ))}
      </div>
    </div>
  )
}
