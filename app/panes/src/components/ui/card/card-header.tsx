'use client'

import type { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { useCardSlot } from '@/components/ui/card/use-card-slot'

const CARD_HEADER_CLASS =
  'grid auto-rows-min grid-rows-[auto_auto] items-start gap-1.5 p-6 in-[[data-slot=card]:has(>[data-slot=card-panel])]:pb-4 has-data-[slot=card-action]:grid-cols-[1fr_auto]'

export function CardHeader(props: useRender.ComponentProps<'div'>): React.ReactElement {
  return useCardSlot('card-header', CARD_HEADER_CLASS, props)
}
