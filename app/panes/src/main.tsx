import './index.css'
import { ensureStartupAppearanceApplied } from '@/features/settings/lib/appearance/appearance-bootstrap'
import { installHostHooks } from '@/features/hosts/lib/install-host-hooks'

ensureStartupAppearanceApplied()
installHostHooks()

const hash = window.location.hash
const isMobileSidebar = hash.startsWith('#/mobile-sidebar')
const isMobileSettings = hash.startsWith('#/mobile-settings')
const isMobileFiles = hash.startsWith('#/mobile-files')

void (isMobileSidebar
  ? import('./mobile-sidebar-main')
  : isMobileSettings
    ? import('./mobile-settings-main')
    : isMobileFiles
      ? import('./mobile-files-main')
      : import('./app-main'))
