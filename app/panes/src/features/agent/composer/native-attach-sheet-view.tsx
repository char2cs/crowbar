import { useEffect, useEffectEvent } from 'react'
import {
  onNativeChromeIntent,
  setNativeAttachSheet,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeAttachSheet } from '@/features/window/native-chrome/types/sheet/native-attach-sheet'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'

interface NativeAttachSheetProps {
  open: boolean
  sheet: Omit<NativeAttachSheet, 'open'>
  onIntent: (intent: NativeChromeIntent) => void
}

export function NativeAttachSheetView({ open, sheet, onIntent }: NativeAttachSheetProps) {
  const key = JSON.stringify(sheet)
  useEffect(() => {
    if (open) setNativeAttachSheet({ open: true, ...(JSON.parse(key) as typeof sheet) })
  }, [open, key])
  const close = useEffectEvent(() =>
    setNativeAttachSheet({ open: false, ...(JSON.parse(key) as typeof sheet) }),
  )
  useEffect(() => {
    if (!open) return
    return close
  }, [open])

  const handle = useEffectEvent(onIntent)
  useEffect(() => {
    if (!open) return
    return onNativeChromeIntent(handle)
  }, [open])
  return null
}
