import { useEffect, useEffectEvent, type RefObject } from 'react'

export function useOnCancel(ref: RefObject<HTMLInputElement | null>, handler: (() => void) | null) {
  const onCancel = useEffectEvent(() => handler?.())
  const listening = handler !== null
  useEffect(() => {
    const input = ref.current
    if (!listening || !input) return
    input.addEventListener('cancel', onCancel)
    return () => input.removeEventListener('cancel', onCancel)
  }, [ref, listening])
}
