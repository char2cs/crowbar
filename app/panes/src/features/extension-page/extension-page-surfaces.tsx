import { useState } from 'react'
import type { ExtensionPageContent } from '@/features/extension-page/extension-page-content'
import { ExtensionPage } from '@/features/extension-page/extension-page'
import { sidebarSurfaceOf, sidebarSurfaceRoot } from '@/features/panes/lib/chat/sidebar-surface'

const WARM_HIDDEN = 2

interface ExtensionPageSurfacesProps {
  pages: readonly ExtensionPageContent[]
  paneId: string
  activeId: string | null
  showing: boolean
}

function useWarmPages(
  pages: readonly ExtensionPageContent[],
  activeId: string | null,
  showing: boolean,
): ExtensionPageContent[] {
  const [shown, setShown] = useState<readonly string[]>([])
  const onScreen = showing && pages.some((page) => page.id === activeId) ? activeId : null
  if (onScreen && shown[0] !== onScreen) {
    setShown([onScreen, ...shown.filter((id) => id !== onScreen)])
  }
  const open = shown.filter((id) => pages.some((page) => page.id === id))
  const warm = new Set(open.slice(0, WARM_HIDDEN + 1))
  return pages.filter((page) => warm.has(page.id)).sort((a, b) => a.id.localeCompare(b.id))
}

export function ExtensionPageSurfaces({
  pages,
  paneId,
  activeId,
  showing,
}: ExtensionPageSurfacesProps) {
  return useWarmPages(pages, activeId, showing).map((page) => {
    const isActive = page.id === activeId
    return (
      <div
        key={page.id}
        {...sidebarSurfaceRoot(sidebarSurfaceOf(page.type))}
        className="absolute inset-0 outline-none data-[active=false]:invisible"
        data-active={isActive}
        inert={!isActive}
      >
        <ExtensionPage content={page} paneId={paneId} active={isActive && showing} />
      </div>
    )
  })
}
