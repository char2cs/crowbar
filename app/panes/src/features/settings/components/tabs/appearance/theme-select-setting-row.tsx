import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SettingSelect } from '@/features/settings/components/form/setting-select'
import { useSettingField } from '@/features/settings/hooks/use-setting-field'
import { useThemeOptions } from '@/features/settings/hooks/use-theme-options'

type ThemeSetting = 'theme' | 'iconTheme'

interface ThemeSelectSettingRowProps {
  setting: ThemeSetting
  registry: Parameters<typeof useThemeOptions>[0]
  label: string
  description: string
}

export function ThemeSelectSettingRow({
  setting,
  registry,
  label,
  description,
}: ThemeSelectSettingRowProps) {
  const field = useSettingField(setting)
  const options = useThemeOptions(registry, field.value)
  const select = (value: string | null) => {
    if (value) field.set(value)
  }
  return (
    <SettingRow
      label={label}
      description={description}
      onReset={field.reset}
      canReset={field.canReset}
    >
      <SettingSelect options={options} value={field.value} width="wide" onValueChange={select} />
    </SettingRow>
  )
}
