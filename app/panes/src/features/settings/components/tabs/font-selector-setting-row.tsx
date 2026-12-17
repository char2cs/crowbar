import { FontSelector } from '@/features/settings/components/font-selector'
import { SettingRow } from '@/features/settings/components/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/settings-control-widths'
import { useSettingField } from '@/features/settings/hooks/use-setting-field'

type FontSetting = 'uiFontFamily' | 'headingFontFamily'

interface FontSelectorSettingRowProps {
  setting: FontSetting
  label: string
  description: string
}

export function FontSelectorSettingRow({
  setting,
  label,
  description,
}: FontSelectorSettingRowProps) {
  const field = useSettingField(setting)
  return (
    <SettingRow
      label={label}
      layout="stacked"
      description={description}
      onReset={field.reset}
      canReset={field.canReset}
    >
      <FontSelector
        value={field.value}
        onChange={field.set}
        className={SETTINGS_CONTROL_WIDTHS.text}
        monospaceOnly={false}
      />
    </SettingRow>
  )
}
