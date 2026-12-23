import { SettingSelect } from '@/features/settings/components/form/setting-select'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import type { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/form/settings-control-widths'
import { useSettingField } from '@/features/settings/hooks/use-setting-field'
import type { Settings } from '@/features/settings/types/settings'

type StringSetting = {
  [K in keyof Settings]: Settings[K] extends string ? K : never
}[keyof Settings]

interface SelectSettingRowProps<K extends StringSetting> {
  setting: K
  label: string
  description: string
  options: readonly { value: string; label: string }[]
  width?: keyof typeof SETTINGS_CONTROL_WIDTHS
  layout?: 'inline' | 'stacked'
}

export function SelectSettingRow<K extends StringSetting>({
  setting,
  label,
  description,
  options,
  width,
  layout,
}: SelectSettingRowProps<K>) {
  const field = useSettingField(setting)
  const select = (value: string | null) => {
    if (value) field.set(value as Settings[K])
  }
  return (
    <SettingRow
      label={label}
      description={description}
      layout={layout}
      onReset={field.reset}
      canReset={field.canReset}
    >
      <SettingSelect options={options} value={field.value} width={width} onValueChange={select} />
    </SettingRow>
  )
}
