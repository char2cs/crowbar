import { Select, SelectContent } from '@/components/ui/select/select'
import { SelectTrigger } from '@/components/ui/select/select-trigger'
import { SelectValue } from '@/components/ui/select/select-value'
import { SelectItem } from '@/components/ui/select/select-item'
import type { useFontSelection } from '@/features/settings/hooks/font/use-font-selection'

interface FontSelectorProps {
  value: string
  fontOptions: ReturnType<typeof useFontSelection>['fontOptions']
  onChange: (fontFamily: string) => void
  className?: string
}

export const FontSelector = ({
  value,
  fontOptions,
  onChange,
  className = '',
}: FontSelectorProps) => {
  const handleValueChange = (fontFamily: string | null) => {
    if (fontFamily) onChange(fontFamily)
  }

  return (
    <Select items={fontOptions} value={value} onValueChange={handleValueChange}>
      <SelectTrigger size="sm" className={className}>
        <SelectValue placeholder="Select font" />
      </SelectTrigger>
      <SelectContent>
        {fontOptions.map((opt) => (
          <SelectItem key={opt.value} value={opt.value}>
            {opt.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
