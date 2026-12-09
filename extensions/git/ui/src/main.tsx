import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { routeFromHash } from '@/route'

export type { PaneClient } from '@crowbar/pane-sdk'

createRoot(document.getElementById('root') as HTMLElement).render(
  <StrictMode>
    <main>{routeFromHash(window.location.hash)}</main>
  </StrictMode>,
)
