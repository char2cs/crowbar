'use client'

import type { useRender } from '@base-ui/react/use-render'
import type React from 'react'
import { useCardSlot } from '@/components/ui/card/use-card-slot'

const CARD_CLASS =
  'relative flex flex-col rounded-2xl border bg-card not-dark:bg-clip-padding text-card-foreground shadow-xs/5 before:pointer-events-none before:absolute before:inset-0 before:rounded-[calc(var(--radius-2xl)-1px)] before:shadow-[0_1px_--theme(--color-black/4%)] dark:before:shadow-[0_-1px_--theme(--color-white/6%)]'

export function Card(props: useRender.ComponentProps<'div'>): React.ReactElement {
  return useCardSlot('card', CARD_CLASS, props)
}
