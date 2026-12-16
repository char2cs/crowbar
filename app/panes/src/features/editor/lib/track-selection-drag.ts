import { beginSelectionDrag, endSelectionDrag, releaseSelectionDrag } from './selection-drag'

const PRIMARY_BUTTON = 0

class DragTracker {
  private held = false

  constructor(private readonly onRelease: () => void) {}

  readonly onPointerDown = (event: PointerEvent): void => {
    if (event.button !== PRIMARY_BUTTON || this.held) return
    this.held = true
    beginSelectionDrag()
  }

  readonly onPointerUp = (): void => {
    if (!this.held) return
    this.held = false
    endSelectionDrag()
    this.onRelease()
  }

  release(): void {
    releaseSelectionDrag(this.held)
    this.held = false
  }
}

export function trackSelectionDrag(container: HTMLElement, onRelease: () => void): () => void {
  const tracker = new DragTracker(onRelease)
  container.addEventListener('pointerdown', tracker.onPointerDown)
  window.addEventListener('pointerup', tracker.onPointerUp)
  window.addEventListener('pointercancel', tracker.onPointerUp)
  return () => {
    container.removeEventListener('pointerdown', tracker.onPointerDown)
    window.removeEventListener('pointerup', tracker.onPointerUp)
    window.removeEventListener('pointercancel', tracker.onPointerUp)
    tracker.release()
  }
}
