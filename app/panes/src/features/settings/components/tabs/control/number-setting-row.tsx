import NumberInput from '@/components/ui/input/number-input'
import { useSettingField } from '@/features/settings/hooks/field/use-setting-field'
import type { Settings } from '@/features/settings/types/state/settings'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '../../row/settings-control-widths'

type NumberSetting = {
  [K in keyof Settings]: Settings[K] extends number ? K : never
}[keyof Settings]

interface NumberSettingRowProps {
  setting: NumberSetting
  label: string
  description: string
  min: string
  max: string
  step?: string | number
  width?: keyof typeof SETTINGS_CONTROL_WIDTHS
  ariaLabelOf?: (value: number) => string
}

export function NumberSettingRow({
  setting,
  label,
  description,
  min,
  max,
  step,
  width = 'numberCompact',
  ariaLabelOf,
}: NumberSettingRowProps) {
  const field = useSettingField(setting)
  return (
    <SettingRow
      label={label}
      description={description}
      onReset={field.reset}
      canReset={field.canReset}
    >
      <NumberInput
        min={min}
        max={max}
        step={step}
        value={field.value}
        onChange={field.set}
        className={SETTINGS_CONTROL_WIDTHS[width]}
        size="xs"
        aria-label={ariaLabelOf?.(field.value)}
      />
    </SettingRow>
  )
}
