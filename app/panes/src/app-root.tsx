import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { MotionConfig } from 'framer-motion'
import { RouterProvider } from '@tanstack/react-router'
import type { AnyRouter } from '@tanstack/react-router'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { PrimitiveDialogProvider } from '@/components/ui/primitive-dialog/primitive-dialog-provider'
import { hydrateCriticalStores } from '@/features/window/lib/boot'
import { report } from '@/lib/errors/report'

const ROOT_ELEMENT_ID = 'root'
const RESTORE_FAILED_ACTION = 'Restore the last session'

function AppRoot({ router }: { router: AnyRouter }) {
  return (
    <StrictMode>
      <MotionConfig reducedMotion="user">
        <TooltipProvider>
          <PrimitiveDialogProvider>
            <RouterProvider router={router} />
          </PrimitiveDialogProvider>
        </TooltipProvider>
      </MotionConfig>
    </StrictMode>
  )
}

function mountApp(router: AnyRouter): void {
  const container = document.getElementById(ROOT_ELEMENT_ID)
  if (!container) throw new Error(`#${ROOT_ELEMENT_ID} is missing from the page`)
  createRoot(container).render(<AppRoot router={router} />)
}

export function startApp(router: AnyRouter): Promise<void> {
  return hydrateCriticalStores()
    .catch((err: unknown) => report(err, { action: RESTORE_FAILED_ACTION }))
    .finally(() => mountApp(router))
}
