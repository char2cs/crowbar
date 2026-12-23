import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { initializeIconThemes } from '@/extensions/icon-theme-initializer'
import { MobileSettingsPage } from '@/features/settings/components/mobile/mobile-settings-page'
import { startSettingsStorageSync } from '@/features/settings/lib/storage/settings-storage-sync'
import { initializeSettingsStore } from '@/features/settings/stores/settings-store'

initializeIconThemes()
void initializeSettingsStore()
startSettingsStorageSync()
document.body.classList.add('bg-background')

const rootElement = document.getElementById('root')
if (!rootElement) throw new Error('mobile: #root element is missing')

createRoot(rootElement).render(
  <StrictMode>
    <TooltipProvider>
      <MobileSettingsPage />
    </TooltipProvider>
  </StrictMode>,
)
