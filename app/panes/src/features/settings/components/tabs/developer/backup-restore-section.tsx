import { useRef } from 'react'
import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import Section from '@/features/settings/components/form/settings-section'
import { SettingActionButton } from '@/features/settings/components/tabs/setting-action-button'
import { downloadSettingsFile } from '@/features/settings/lib/transfer/settings-download'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { toast } from '@/features/window/stores/notice/toast-store'

function handleExport() {
  downloadSettingsFile(useSettingsStore.getState().settings)
  toast.success('Settings exported', 'Saved crowbar-settings.json to your downloads.')
}

async function importSettingsFile(file: File) {
  const text = await file.text()
  const ok = useSettingsStore.getState().updateSettingsFromJSON(text)
  if (!ok) {
    toast.error('Import failed', 'The file is not a valid Crowbar settings export.')
    return
  }
  toast.success('Settings imported', 'Your settings have been restored from the file.')
}

async function handleImportFile(event: React.ChangeEvent<HTMLInputElement>) {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (!file) return

  try {
    await importSettingsFile(file)
  } catch {
    toast.error('Import failed', 'Could not read the selected file.')
  }
}

async function handleReset() {
  const confirmed = await primitiveConfirm(
    'Reset all settings to their defaults? This cannot be undone.',
    {
      title: 'Reset settings',
      confirmLabel: 'Reset all',
      cancelLabel: 'Cancel',
    },
  )
  if (!confirmed) return

  await useSettingsStore.getState().resetToDefaults()
  toast.success('Settings reset', 'All settings have been restored to their defaults.')
}

function ExportRow() {
  return (
    <SettingRow
      label="Export settings"
      description="Download all current settings as a versioned crowbar-settings.json file."
    >
      <SettingActionButton onClick={handleExport}>Export settings</SettingActionButton>
    </SettingRow>
  )
}

function ImportRow() {
  const fileInputRef = useRef<HTMLInputElement>(null)
  return (
    <SettingRow
      label="Import settings"
      description="Restore settings from a previously exported crowbar-settings.json file."
    >
      <SettingActionButton onClick={() => fileInputRef.current?.click()}>
        Import settings
      </SettingActionButton>
      <input
        ref={fileInputRef}
        type="file"
        accept="application/json"
        className="hidden"
        onChange={handleImportFile}
      />
    </SettingRow>
  )
}

function ResetRow() {
  return (
    <SettingRow
      label="Reset all settings"
      description="Restore every setting to its default value. This cannot be undone."
    >
      <SettingActionButton variant="destructive" onClick={() => void handleReset()}>
        Reset all
      </SettingActionButton>
    </SettingRow>
  )
}

export function BackupRestoreSection() {
  return (
    <Section
      title="Backup & Restore"
      description="Export your settings to a file, import a previous export, or reset everything to defaults."
    >
      <ExportRow />
      <ImportRow />
      <ResetRow />
    </Section>
  )
}
