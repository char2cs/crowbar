import { Select, SelectContent } from '@/components/ui/select/select'
import { SelectItem } from '@/components/ui/select/select-item'
import { SelectTrigger } from '@/components/ui/select/select-trigger'
import { SelectValue } from '@/components/ui/select/select-value'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/form/settings-control-widths'

interface SettingSelectProps {
  options: readonly { value: string; label: string }[]
  value: string
  onValueChange: (value: string | null) => void
  width?: keyof typeof SETTINGS_CONTROL_WIDTHS
  placeholder?: string
}

export function SettingSelect({
  options,
  value,
  onValueChange,
  width = 'default',
  placeholder,
}: SettingSelectProps) {
  return (
    <Select items={options} value={value} onValueChange={onValueChange}>
      <SelectTrigger size="sm" className={SETTINGS_CONTROL_WIDTHS[width]}>
        <SelectValue placeholder={placeholder} />
      </SelectTrigger>
      <SelectContent>
        {options.map((opt) => (
          <SelectItem key={opt.value} value={opt.value}>
            {opt.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
