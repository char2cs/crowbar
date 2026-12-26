import { useCallback, useEffect, useEffectEvent, useRef } from 'react'
import type { ClaimOpen } from '@/features/agent/composer/new-thread-footer/chip/claim-open'

type Claim = Exclude<ReturnType<ClaimOpen>, false>

export function useOpensItself(claimOpen: ClaimOpen | undefined, openNow: (claim: Claim) => void) {
  const asked = claimOpen !== undefined
  const openOnce = useEffectEvent(() => {
    const claim = claimOpen?.()
    if (claim) openNow(claim)
  })
  useEffect(() => {
    if (asked) openOnce()
  }, [asked])
}

export function useFocusOnShow() {
  const frame = useRef(0)
  const typed = useRef(false)
  const noteTyping = useCallback(() => {
    typed.current = true
  }, [])
  const cancelFrame = useCallback(() => window.cancelAnimationFrame(frame.current), [])
  const cancel = useCallback(() => {
    cancelFrame()
    typed.current = false
    document.removeEventListener('beforeinput', noteTyping, true)
  }, [cancelFrame, noteTyping])
  const listenForTyping = useCallback(() => {
    document.addEventListener('beforeinput', noteTyping, true)
  }, [noteTyping])
  const show = useCallback(
    (node: HTMLElement | null) => {
      if (!node || typed.current) return
      frame.current = window.requestAnimationFrame(() => node.focus())
      return cancelFrame
    },
    [cancelFrame],
  )
  useEffect(() => cancel, [cancel])
  return { show, cancel, listenForTyping, noteTyping }
}
