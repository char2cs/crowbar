import { Info } from '@phosphor-icons/react'
import { useEffect } from 'react'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SettingSelect } from '@/features/settings/components/row/setting-select'
import { useSettingField } from '@/features/settings/hooks/field/use-setting-field'
import { buildTerminalFontOptions } from '@/features/settings/lib/font/terminal-font-options'
import { useFontStore } from '@/features/settings/stores/font-store'
import Tooltip from '@/components/ui/tooltip/tooltip'

const FONT_HELP_TEXT =
  'Note: Selected font must be installed on your system to work correctly. If icons are missing, try installing a Nerd Font.'

export function TerminalFontFamilyRow() {
  const field = useSettingField('terminalFontFamily')
  const monospaceFonts = useFontStore.use.monospaceFonts()
  const { loadMonospaceFonts } = useFontStore.use.actions()

  useEffect(() => {
    void loadMonospaceFonts()
  }, [loadMonospaceFonts])

  const select = (value: string | null) => {
    if (value) field.set(value)
  }

  return (
    <SettingRow
      label="Font Family"
      layout="stacked"
      description="Font family for the integrated terminal. Select a Nerd Font for best icon support."
      onReset={field.reset}
      canReset={field.canReset}
    >
      <div className="flex items-center gap-2">
        <SettingSelect
          options={buildTerminalFontOptions(monospaceFonts, field.value)}
          value={field.value}
          width="xwide"
          placeholder="Select font..."
          onValueChange={select}
        />
        <Tooltip content={FONT_HELP_TEXT} side="left">
          <Info className="size-4 cursor-help text-muted-foreground transition-colors hover:text-foreground" />
        </Tooltip>
      </div>
    </SettingRow>
  )
}
