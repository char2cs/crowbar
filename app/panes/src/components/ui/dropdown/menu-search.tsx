import type { ComponentProps } from 'react'
import { MagnifyingGlass as Search } from '@phosphor-icons/react'
import { Input } from '@/components/ui/input/input'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

export function MenuSearch(props: Omit<ComponentProps<typeof Input>, 'type' | 'leftIcon'>) {
  return (
    <label className="block border-border/60 border-b px-1.5 pb-1.5 pt-0.5 pointer-coarse:py-1.75">
      <Input {...LITERAL_TEXT} {...props} type="text" leftIcon={Search} />
    </label>
  )
}
