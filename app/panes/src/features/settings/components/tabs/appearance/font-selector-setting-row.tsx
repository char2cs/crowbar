import { FontSelector } from '@/features/settings/components/font/font-selector'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/row/settings-control-widths'
import { useFontSettingField } from '@/features/settings/hooks/font/use-font-setting-field'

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
  const { field, resolvedValue, fontOptions } = useFontSettingField(setting)
  return (
    <SettingRow
      label={label}
      layout="stacked"
      description={description}
      onReset={field.reset}
      canReset={field.canReset}
    >
      <FontSelector
        value={resolvedValue}
        fontOptions={fontOptions}
        onChange={field.set}
        className={SETTINGS_CONTROL_WIDTHS.text}
      />
    </SettingRow>
  )
}
