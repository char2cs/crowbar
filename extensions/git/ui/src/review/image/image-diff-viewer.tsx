import { Minus, Plus, MagnifyingGlassMinus, MagnifyingGlassPlus } from '@phosphor-icons/react'
import { useState } from 'react'
import { getImgSrc } from './image-source'
import type { ListedFile } from '@/listing/listed-file'
import type { ChangedImages } from './changed-images'
import { Button } from '@/review/control/button'

const ZOOM_STEP = 0.25

const MIN_ZOOM = 0.25

const MAX_ZOOM = 4

const PERCENT = 100

const ADDED = 'added'

const REMOVED = 'removed'

const NEW_FILE: readonly ListedFile['status'][] = ['added', 'untracked']

type PanelTone = typeof ADDED | typeof REMOVED

interface Panel {
  label: string
  tone: PanelTone
  src: string | undefined
  alt: string
}

interface ImageDiffViewerProps {
  file: ListedFile
  images: ChangedImages
}

function panelsOf({ path, oldPath, status }: ListedFile, images: ChangedImages): Panel[] {
  const oldSrc = getImgSrc(images.old, oldPath ?? path)
  const newSrc = getImgSrc(images.new, path)
  if (NEW_FILE.includes(status)) {
    return [{ label: 'New Image', tone: ADDED, src: newSrc, alt: path }]
  }
  if (status === 'deleted') {
    return [{ label: 'Removed Image', tone: REMOVED, src: oldSrc, alt: path }]
  }
  const removed: Panel = {
    label: 'Removed',
    tone: REMOVED,
    src: oldSrc,
    alt: `${path} (old)`,
  }
  const added: Panel = { label: 'Added', tone: ADDED, src: newSrc, alt: `${path} (new)` }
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

export function ImageDiffViewer({ file, images }: ImageDiffViewerProps) {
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
        {panelsOf(file, images).map((panel) => (
          <ImagePanel key={panel.label} panel={panel} zoom={zoom} />
        ))}
      </div>
    </div>
  )
}
