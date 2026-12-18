import { useCallback, useEffect, useRef, useState } from 'react'
import { report } from '@/lib/errors/report'
import { browserApi } from '@/lib/browser/browser-bridge'
import { toast } from '@/features/window/stores/notice/toast-store'
import { cancelPick, formatPointer, pickPointer } from '@/features/browser/lib/pointer/pointer'

interface Options {
  bufferId: string
  visible: boolean
}

function cancelInFlight(bufferId: string) {
  void cancelPick(bufferId).catch((err: unknown) => report(err, { action: 'Cancel the pick' }))
}

function reportPickFailure(err: unknown) {
  report(err, { action: 'Could not pick', fallback: typeof err === 'string' ? err : undefined })
}

async function copyPick(bufferId: string) {
  const result = await pickPointer(bufferId)
  if (!result) return
  await browserApi.copyText(formatPointer(result, bufferId))
  const count = result.items.length + result.more
  toast.success('Pointer copied', count > 1 ? `${count} items` : undefined)
}

export function usePointerPick({ bufferId, visible }: Options) {
  const [picking, setPicking] = useState(false)
  const inFlight = useRef(false)

  const stop = useCallback(() => {
    if (inFlight.current) cancelInFlight(bufferId)
  }, [bufferId])

  const start = useCallback(async () => {
    inFlight.current = true
    setPicking(true)
    await copyPick(bufferId).catch(reportPickFailure)
    inFlight.current = false
    setPicking(false)
  }, [bufferId])

  const toggle = useCallback(() => {
    if (inFlight.current) return stop()
    void start()
  }, [start, stop])

  useEffect(() => {
    if (!picking || !visible) return
    return stop
  }, [picking, visible, stop])

  return { picking, toggle }
}
