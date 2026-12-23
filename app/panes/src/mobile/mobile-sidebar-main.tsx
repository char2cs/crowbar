import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { initializeSettingsStore } from '@/features/settings/stores/settings-store'
import { startSettingsStorageSync } from '@/features/settings/lib/storage/settings-storage-sync'
import { MobileSidebarPage } from '@/features/window/components/mobile/mobile-sidebar-page'

void initializeSettingsStore()
startSettingsStorageSync()
document.documentElement.setAttribute('data-chrome-page', '')
document.body.classList.add('bg-chrome-bg')

const rootElement = document.getElementById('root')
if (!rootElement) throw new Error('mobile: #root element is missing')

createRoot(rootElement).render(
  <StrictMode>
    <TooltipProvider>
      <MobileSidebarPage />
    </TooltipProvider>
  </StrictMode>,
)
