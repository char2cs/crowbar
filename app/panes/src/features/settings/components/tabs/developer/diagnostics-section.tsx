import { useState } from 'react'
import type { Dispatch, SetStateAction } from 'react'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import Section from '@/features/settings/components/row/settings-section'
import { SettingActionButton } from '@/features/settings/components/tabs/control/setting-action-button'
import { toast } from '@/features/window/stores/notice/toast-store'
import { exportDiagnostics } from '@/lib/diagnostic/diagnostics-export'
import { report } from '@/lib/errors/report'

async function runDiagnosticsExport(setExporting: Dispatch<SetStateAction<boolean>>) {
  setExporting(true)
  try {
    const path = await exportDiagnostics()
    toast.success('Diagnostics exported', path)
  } catch (e) {
    report(e, { action: 'Diagnostics export failed' })
  } finally {
    setExporting(false)
  }
}

export function DiagnosticsSection() {
  const [exportingDiagnostics, setExportingDiagnostics] = useState(false)

  return (
    <Section
      title="Diagnostics"
      description="For bug reports: collect the backend and app logs plus a live backend snapshot into a single zip."
    >
      <SettingRow
        label="Export diagnostics"
        description="Bundles the daemon log (crashes, watchdog dumps), the app log, fresh goroutine/heap dumps, and version info into your Downloads folder."
      >
        <SettingActionButton
          disabled={exportingDiagnostics}
          onClick={() => void runDiagnosticsExport(setExportingDiagnostics)}
        >
          {exportingDiagnostics ? 'Exporting…' : 'Export diagnostics'}
        </SettingActionButton>
      </SettingRow>
    </Section>
  )
}
