import { useEffect, useRef } from 'react'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { stashPrompt } from '@/features/agent/composer/lib/prompt-stash-persistence'
import { stopTurn } from '@/features/agent/stores/chat-outbox'

interface TakeBackDeps {
  wsId: string
  chatId: string
  working: boolean
  putBackInComposer: (text: string) => boolean
  withdraw: () => Promise<string | null> | null
  retract: () => Promise<string | null> | null
}

const SAVED_PROMPTS_FULL = 'The saved prompts are full or unavailable.'
const KEEP_FAILURE = { action: 'Couldn’t keep the prompt you took back' }

type ShownChat = { current: string | null }

function takeBackSettler(
  wsId: string,
  shownChat: ShownChat,
  putBackInComposer: (text: string) => boolean,
) {
  return (chatId: string, text: string | null) => {
    if (text === null) return
    if (shownChat.current === chatId && putBackInComposer(text)) return
    if (stashPrompt(wsId, chatId, text)) return
    report(new UserFacingError(SAVED_PROMPTS_FULL), KEEP_FAILURE)
  }
}

function clearShown(shownChat: ShownChat) {
  shownChat.current = null
}

function useShownChat(chatId: string): ShownChat {
  const shownChat = useRef<string | null>(null)
  useEffect(() => {
    shownChat.current = chatId
    return () => clearShown(shownChat)
  }, [chatId])
  return shownChat
}

export function usePromptTakeBack({
  wsId,
  chatId,
  working,
  putBackInComposer,
  withdraw,
  retract,
}: TakeBackDeps) {
  const shownChat = useShownChat(chatId)
  const settle = takeBackSettler(wsId, shownChat, putBackInComposer)

  const putBack = (taken: Promise<string | null> | null) => {
    void taken?.then((text) => settle(chatId, text))
    return taken !== null
  }

  return {
    stop: () => (working ? void stopTurn(wsId, chatId) : void putBack(withdraw())),
    retract: () => putBack(retract()),
  }
}
