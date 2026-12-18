import { Switch } from '@/components/ui/toggle/switch'
import { useSettingField } from '@/features/settings/hooks/field/use-setting-field'
import type { Settings } from '@/features/settings/types/state/settings'
import { SettingRow } from '@/features/settings/components/row/setting-row'

type BooleanSetting = {
  [K in keyof Settings]: Settings[K] extends boolean ? K : never
}[keyof Settings]

interface SwitchSettingRowProps {
  setting: BooleanSetting
  label: string
  description: string
  testId?: string
}

export function SwitchSettingRow({ setting, label, description, testId }: SwitchSettingRowProps) {
  const field = useSettingField(setting)
  return (
    <SettingRow
      label={label}
      description={description}
      onReset={field.reset}
      canReset={field.canReset}
    >
      <Switch data-testid={testId} checked={field.value} onChange={field.set} size="sm" />
    </SettingRow>
  )
}
