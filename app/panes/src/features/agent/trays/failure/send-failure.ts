import type { SendFailure } from '@/features/agent/stores/sending/send-failure'

interface SendFailureText {
  headline: string
  hint: string
}

const NOT_SENT = 'Your message was not sent'
const CHECK_CONNECTION = 'Your message is back in the box. Check the connection and send it again.'

export function describeSendFailure({ code, message }: SendFailure): SendFailureText {
  switch (code) {
    case 'session_lost':
      return {
        headline: 'The session was lost',
        hint: 'Start a new conversation to send this.',
      }
    case 'prompt_submit_unsupported':
      return {
        headline: 'This agent can’t take typed messages here',
        hint: 'Use its terminal instead.',
      }
    case 'too_large':
      return {
        headline: 'Your message is too large to send',
        hint: 'It is back in the box. Shorten it and try again.',
      }
    case 'chat_busy':
      return {
        headline: NOT_SENT,
        hint: 'The agent is still working and this computer runs an older Crowbar that can’t keep messages. Yours is back in the box; send it when the agent is done.',
      }
    case 'request_outcome_uncertain':
      return {
        headline: 'It is not clear if your message arrived',
        hint: 'Look at the last messages before you send it again.',
      }
    case 'agent_not_started':
    case 'failed_dependency':
      return { headline: NOT_SENT, hint: message }
    default:
      return { headline: NOT_SENT, hint: CHECK_CONNECTION }
  }
}
