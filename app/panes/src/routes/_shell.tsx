import { createFileRoute } from '@tanstack/react-router'
import { BrowserShell } from '@/components/layout/browser/browser-shell'

export const Route = createFileRoute('/_shell')({
  component: BrowserShell,
})
