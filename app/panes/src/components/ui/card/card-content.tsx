'use client'

import type { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { useCardSlot } from '@/components/ui/card/use-card-slot'

const CARD_CONTENT_CLASS =
  'flex-1 p-6 in-[[data-slot=card]:has(>[data-slot=card-header]:not(.border-b))]:pt-0 in-[[data-slot=card]:has(>[data-slot=card-footer]:not(.border-t))]:pb-0'

export function CardContent(props: useRender.ComponentProps<'div'>): React.ReactElement {
  return useCardSlot('card-panel', CARD_CONTENT_CLASS, props)
}
