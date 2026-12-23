import { lazy, Suspense, useEffect, useState } from 'react'
import type { SettingsTab } from '@/features/window/stores/settings-tab'
import { useSurfaceThemeColor } from '@/features/window/hooks/use-surface-theme-color'
import { receiveShellSnapshots } from '@/lib/shell/shell-page-bridge'

const PHONE_TABS = {
  appearance: lazy(() =>
    import('../tabs/appearance/appearance-settings').then((m) => ({
      default: m.AppearanceSettings,
    })),
  ),
  terminal: lazy(() =>
    import('../tabs/terminal/terminal-settings').then((m) => ({ default: m.TerminalSettings })),
  ),
  providers: lazy(() =>
    import('./mobile-agents-settings').then((m) => ({ default: m.MobileAgentsSettings })),
  ),
  extensions: lazy(() =>
    import('./mobile-extensions-settings').then((m) => ({ default: m.MobileExtensionsSettings })),
  ),
} satisfies Partial<Record<SettingsTab, unknown>>

function PhoneTabContent({ tab }: { tab: SettingsTab }) {
  const Tab = PHONE_TABS[tab as keyof typeof PHONE_TABS]
  return (
    Tab && (
      <Suspense>
        <Tab />
      </Suspense>
    )
  )
}

export function MobileSettingsPage() {
  useSurfaceThemeColor()
  const [tab, setTab] = useState<SettingsTab | null>(null)
  useEffect(() => receiveShellSnapshots<SettingsTab | null>('tab', setTab), [])
  return (
    <main className="flex h-dvh flex-col overflow-hidden bg-background pb-[env(safe-area-inset-bottom)] text-foreground [--settings-section-title:var(--ui-text-lg)]">
      <div
        data-settings-content=""
        className="min-h-0 flex-1 overflow-y-auto px-4 py-3 [--app-ui-control-font-size:var(--ui-text-sm)]"
      >
        {tab && <PhoneTabContent tab={tab} />}
      </div>
    </main>
  )
}
