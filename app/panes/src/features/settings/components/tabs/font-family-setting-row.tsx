import { useFontSettingField } from '@/features/settings/hooks/use-font-setting-field'
import { SettingRow } from '@/features/settings/components/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '../settings-control-widths'
import { FontSelector } from '../font-selector'

export function FontFamilySettingRow() {
  const { field, resolvedValue, fontOptions } = useFontSettingField('fontFamily', true)
  return (
    <SettingRow
      label="Editor Font Family"
      description="Font family for code editor"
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
