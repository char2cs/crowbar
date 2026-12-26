'use client'

import type { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { useCardSlot } from '@/components/ui/card/use-card-slot'

export function CardTitle(props: useRender.ComponentProps<'div'>): React.ReactElement {
  return useCardSlot('card-title', 'font-semibold text-lg leading-none', props)
}
