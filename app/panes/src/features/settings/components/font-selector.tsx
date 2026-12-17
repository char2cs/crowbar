import { useEffect } from 'react'
import { useFontSelection } from '@/features/settings/hooks/use-font-selection'
import {
  Select,
  SelectTrigger,
  SelectValue,
  SelectContent,
  SelectItem,
} from '@/components/ui/select'

interface FontSelectorProps {
  value: string
  onChange: (fontFamily: string) => void
  className?: string
  monospaceOnly?: boolean
}

export const FontSelector = ({
  value,
  onChange,
  className = '',
  monospaceOnly = false,
}: FontSelectorProps) => {
  const { resolvedValue, fontOptions } = useFontSelection(value, { monospaceOnly })

  useEffect(() => {
    if (value !== resolvedValue) onChange(resolvedValue)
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
