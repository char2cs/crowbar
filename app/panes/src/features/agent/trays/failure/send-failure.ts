import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'

interface SendFailureText {
  headline: string
  hint: string
  final: boolean
}

const NOT_SENT = 'Your message was not sent'
const CHECK_CONNECTION = 'Check the connection and try again.'

const neverStarted = (said: string | undefined): SendFailureText => ({
  headline: NOT_SENT,
  hint: said ?? CHECK_CONNECTION,
  final: false,
})

export function describeSendFailure(item: Pick<OutboxItem, 'code' | 'error'>): SendFailureText {
  switch (item.code) {
    case 'session_lost':
      return {
        headline: 'The session was lost',
        hint: 'Start a new conversation to send this.',
        final: true,
      }
    case 'prompt_submit_unsupported':
      return {
        headline: 'This agent can’t take typed messages here',
        hint: 'Use its terminal instead.',
        final: true,
      }
    case 'too_large':
      return {
        headline: 'Your message is too large to send',
        hint: 'Shorten it and try again.',
        final: true,
      }
    case 'agent_not_started':
    case 'failed_dependency':
      return neverStarted(item.error)
    default:
      return { headline: NOT_SENT, hint: CHECK_CONNECTION, final: false }
  }
}
