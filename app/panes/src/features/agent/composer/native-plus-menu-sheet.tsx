import { useEffect, useEffectEvent } from 'react'
import {
  onNativeChromeIntent,
  setNativePlusMenu,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativePlusMenu } from '@/features/window/native-chrome/types/sheet/native-plus-menu'

type NativePlusItem = NativePlusMenu['items'][number]

interface NativePlusMenuProps {
  open: boolean
  title: string
  items: NativePlusItem[]
  onPick: (id: string) => void
  onClose: () => void
}

export function NativePlusMenuSheet({ open, title, items, onPick, onClose }: NativePlusMenuProps) {
  const key = JSON.stringify(items)
  useEffect(() => {
    if (!open) return
    setNativePlusMenu({ open, title, items: JSON.parse(key) as NativePlusItem[] })
    return () => setNativePlusMenu({ open: false, title, items: [] })
  }, [open, title, key])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    if (intent.type === 'pickPlusItem') onPick(intent.id)
    if (intent.type === 'closePlusMenu') onClose()
  })
  useEffect(() => {
    if (!open) return
    return onNativeChromeIntent(onIntent)
  }, [open])
  return null
}
