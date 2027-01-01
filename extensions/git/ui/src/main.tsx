import { StrictMode } from 'react'
import '@crowbar/pane-sdk/fonts.css'
import '@/focus.css'
import '@/touch.css'
import { createRoot } from 'react-dom/client'
import { pageFromHash } from './route'

export type { PaneClient } from '@crowbar/pane-sdk'

createRoot(document.getElementById('root') as HTMLElement).render(
  <StrictMode>
    <main>{pageFromHash(window.location.hash)}</main>
  </StrictMode>,
)
