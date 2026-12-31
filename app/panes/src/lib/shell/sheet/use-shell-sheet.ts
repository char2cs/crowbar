import { useEffect, useEffectEvent, useRef, type RefObject } from 'react'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { OpenWish } from '@/sdk/wish/open-wish'
import type { Wish } from '@/sdk/wish/wish'
import type { AskShell } from './ask-shell'
import { useShellSheets } from './shell-sheets'

interface ShownWish {
  open: OpenWish
  text: string
}

function leave(shown: RefObject<ShownWish | null>): void {
  shown.current?.open.close()
  shown.current = null
}

export function useShellSheet(wish: Wish | null, onAnswer: (answer: WishAnswer) => void): void {
  const ask = useShellSheets((state) => state.ask)
  const shown = useRef<ShownWish | null>(null)
  const isWanted = wish !== null
  const text = JSON.stringify(wish)
  const answer = useEffectEvent(onAnswer)
  const show = useEffectEvent((askNow: AskShell) => {
    const open = askNow(JSON.parse(text) as Wish, (given) => answer(given))
    shown.current = { open, text }
  })

  useEffect(() => {
    if (!isWanted || !ask) return
    show(ask)
    return () => leave(shown)
  }, [isWanted, ask])

  useEffect(() => {
    if (!shown.current || shown.current.text === text) return
    shown.current.text = text
    shown.current.open.change(JSON.parse(text) as Wish)
  }, [text])
}
