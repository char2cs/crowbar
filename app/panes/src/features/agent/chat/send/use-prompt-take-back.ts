import { useCallback, useEffect, useRef, type RefObject } from 'react'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { stashPrompt } from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { stopTurn, takeOut } from '@/features/agent/stores/sending/take-back/take-back'

interface TakeBackDeps {
  wsId: string
  chatId: string
  working: boolean
  putBackInComposer: (text: string) => boolean
  focusComposer: () => void
  withdraw: () => Promise<string | null> | null
  retract: () => Promise<string | null> | null
}

function keepTakenBack(wsId: string, chatId: string, text: string): void {
  if (stashPrompt(promptStashRegistry, wsId, chatId, text)) return
  report(new UserFacingError('The saved prompts are full or unavailable.'), {
    action: 'Couldn’t keep the prompt you took back',
  })
}

function clearShown(shown: RefObject<string | null>): () => void {
  return () => {
    shown.current = null
  }
}

function useShownChat(chatId: string): RefObject<string | null> {
  const shown = useRef<string | null>(null)
  useEffect(() => {
    shown.current = chatId
    return clearShown(shown)
  }, [chatId])
  return shown
}

function settleTakeBack(shown: RefObject<string | null>, asked: string, deps: SettleDeps) {
  return (text: string | null) => {
    if (text === null) return
    if (shown.current === asked && deps.putBackInComposer(text)) return
    keepTakenBack(deps.wsId, asked, text)
  }
}

interface SettleDeps {
  wsId: string
  putBackInComposer: (text: string) => boolean
}

export function usePromptTakeBack({
  wsId,
  chatId,
  working,
  putBackInComposer,
  focusComposer,
  withdraw,
  retract,
}: TakeBackDeps) {
  const shown = useShownChat(chatId)

  const putBack = useCallback(
    (taken: Promise<string | null> | null, put = putBackInComposer) => {
      void taken?.then(settleTakeBack(shown, chatId, { wsId, putBackInComposer: put }))
      return taken !== null
    },
    [shown, wsId, chatId, putBackInComposer],
  )

  const putBackToEdit = (text: string) => {
    const isPut = putBackInComposer(text)
    focusComposer()
    return isPut
  }

  const editQueued = (message: QueuedMessage) => {
    focusComposer()
    putBack(takeOut(wsId, chatId, message), putBackToEdit)
  }

  return {
    stop: () => (working ? void stopTurn(wsId, chatId) : void putBack(withdraw())),
    retract: () => putBack(retract()),
    editQueued,
  }
}
