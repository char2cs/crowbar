import NumberInput from '@/components/ui/input/number-input'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/row/settings-control-widths'
import { useSettingField } from '@/features/settings/hooks/field/use-setting-field'
import {
  formatUiFontSize,
  UI_FONT_SIZE_MAX,
  UI_FONT_SIZE_MIN,
  UI_FONT_SIZE_STEP,
} from '@/features/settings/lib/appearance/ui-font-size'
import { cn } from '@/lib/styling/class-names'

export function UiFontSizeRow() {
  const field = useSettingField('uiFontSize')
  return (
    <SettingRow
      label="UI Font Size"
      description="Adjust UI text and icon scale in 0.5px steps"
      onReset={field.reset}
      canReset={field.canReset}
    >
      <NumberInput
        min={String(UI_FONT_SIZE_MIN)}
        max={String(UI_FONT_SIZE_MAX)}
        step={String(UI_FONT_SIZE_STEP)}
        value={field.value}
        onChange={field.set}
        className={cn(SETTINGS_CONTROL_WIDTHS.number, 'tabular-nums')}
        size="xs"
        aria-label={`UI font size: ${formatUiFontSize(field.value)} pixels`}
      />
    </SettingRow>
  )
}
