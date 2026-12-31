import './index.css'
import { ensureStartupAppearanceApplied } from '@/features/settings/lib/appearance/appearance-bootstrap'
import { bindCore } from '@/entries/bind-core'

ensureStartupAppearanceApplied()
bindCore()

void import('./app-main')
