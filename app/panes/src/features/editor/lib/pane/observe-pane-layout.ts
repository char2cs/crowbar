const LAYOUT_MARK = 'data-editor-layout'
const PANE_RESIZING = 'data-pane-resizing'
const PANE_RESIZE_END = 'pane-resize-end'
const MARK_VALUE = '1'

const root = () => document.documentElement

class LayoutScheduler {
  private frame: number | null = null
  private layoutAfterResize = false

  constructor(private readonly layout: () => void) {}

  readonly onResize = (): void => {
    if (root().hasAttribute(PANE_RESIZING)) {
      this.layoutAfterResize = true
      return
    }
    root().setAttribute(LAYOUT_MARK, MARK_VALUE)
    this.schedule(this.layoutThenClearMark)
  }

  readonly onResizeEnd = (): void => {
    if (!this.layoutAfterResize) return
    this.layoutAfterResize = false
    this.schedule(this.layout)
  }

  cancel(): void {
    if (this.frame !== null) cancelAnimationFrame(this.frame)
  }

  private readonly layoutThenClearMark = (): void => {
    this.layout()
    requestAnimationFrame(() => root().removeAttribute(LAYOUT_MARK))
  }

  private schedule(run: () => void): void {
    this.cancel()
    this.frame = requestAnimationFrame(() => {
      this.frame = null
      run()
    })
  }
}

export function observePaneLayout(layout: () => void, container: HTMLElement): () => void {
  const scheduler = new LayoutScheduler(layout)
  const observer = new ResizeObserver(scheduler.onResize)
  observer.observe(container)
  window.addEventListener(PANE_RESIZE_END, scheduler.onResizeEnd)
  return () => {
    observer.disconnect()
    scheduler.cancel()
    window.removeEventListener(PANE_RESIZE_END, scheduler.onResizeEnd)
    root().removeAttribute(LAYOUT_MARK)
  }
}
