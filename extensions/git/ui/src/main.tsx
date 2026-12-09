import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { routeFromHash } from '@/route'

createRoot(document.getElementById('root') as HTMLElement).render(
  <StrictMode>
    <main>{routeFromHash(window.location.hash)}</main>
  </StrictMode>,
)
