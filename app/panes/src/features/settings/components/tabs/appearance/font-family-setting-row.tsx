import { useFontSettingField } from '@/features/settings/hooks/font/use-font-setting-field'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '../../row/settings-control-widths'
import { FontSelector } from '../../font/font-selector'

export function FontFamilySettingRow() {
  const { field, resolvedValue, fontOptions } = useFontSettingField('fontFamily')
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
