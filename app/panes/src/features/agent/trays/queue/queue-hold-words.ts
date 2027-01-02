import type { QueueHold } from '@/features/agent/stores/prompt/queue/queue-hold'

const NEXT_NOT_SENT = 'Your next message could not be sent.'

const WORDS: Record<string, string> = {
  at_terminal:
    'This thread is open in the terminal. Send brings it back to the chat and sends your message.',
  stopped: 'You stopped the agent before your next message was sent.',
  request_outcome_uncertain:
    'Your next message may have reached the agent. Look at the chat before you send it again.',
  daemon_restart: 'Crowbar was restarted on this computer.',
  chat_busy: 'The agent did not take your next message.',
  not_started: 'The agent did not start.',
  agent_not_started: 'The agent did not start.',
  session_lost: 'The session was lost. Start a new conversation to send this.',
  runner_exited: 'The agent stopped before it took your last message.',
  not_acknowledged: 'The agent never took your last message.',
  delivery_failed: 'Your last message did not reach the agent.',
}

export function queueHoldWords({ reason = '', detail }: QueueHold): string {
  const words = WORDS[reason]
  if (words) return words
  return detail ? `${NEXT_NOT_SENT} ${detail}` : NEXT_NOT_SENT
}
