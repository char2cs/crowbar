import { isCoarsePointer } from '@/lib/interaction/coarse-pointer'
import { postShellFrame } from '@/sdk/shell/post-shell-frame'

function topInPage(box: HTMLElement): number {
  const parent = box.offsetParent
  return box.offsetTop + (parent instanceof HTMLElement ? topInPage(parent) : 0)
}

export function tellMessageBoxRoom(box: HTMLElement | null): (() => void) | undefined {
  if (!box || !isCoarsePointer()) return undefined
  let told = 0
  const tell = (height: number) => {
    if (height === told) return
    told = height
    postShellFrame({ kind: 'pane.setDock', height })
  }
  const measure = () => {
    if (box.offsetHeight > 0) tell(Math.max(0, Math.round(window.innerHeight - topInPage(box))))
  }
  const observer = new ResizeObserver(measure)
  observer.observe(box)
  window.addEventListener('resize', measure)
  measure()
  return () => {
    observer.disconnect()
    window.removeEventListener('resize', measure)
    tell(0)
  }
}
