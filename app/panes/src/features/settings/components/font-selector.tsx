import { useEffect } from 'react'
import { useFontSelection } from '@/features/settings/hooks/use-font-selection'
import { Select, SelectContent } from '@/components/ui/select'
import { SelectTrigger } from '@/components/ui/select-trigger'
import { SelectValue } from '@/components/ui/select-value'
import { SelectItem } from '@/components/ui/select-item'

interface FontSelectorProps {
  value: string
  onChange: (fontFamily: string) => void
  className?: string
  monospaceOnly?: boolean
}

function persistResolvedValue({
  value,
  resolvedValue,
  onChange,
}: Pick<FontSelectorProps, 'value' | 'onChange'> & { resolvedValue: string }) {
  if (value !== resolvedValue) onChange(resolvedValue)
}

export const FontSelector = ({
  value,
  onChange,
  className = '',
  monospaceOnly = false,
}: FontSelectorProps) => {
  const { resolvedValue, fontOptions } = useFontSelection(value, { monospaceOnly })

  useEffect(() => {
    persistResolvedValue({ value, resolvedValue, onChange })
  }, [onChange, resolvedValue, value])

  const handleValueChange = (fontFamily: string | null) => {
    if (fontFamily) onChange(fontFamily)
  }

  return (
    <Select items={fontOptions} value={resolvedValue} onValueChange={handleValueChange}>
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
