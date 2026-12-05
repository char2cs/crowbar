import { useEffect, useState } from 'react'
import { readBlob } from '@/features/agent/api/agent-chat-reads'
import { payloadText } from '@/features/agent/transcript/lib/payload-text'
import { useChatHost } from '@/lib/host-resolve'

type Read = { state: 'loading' } | { state: 'read'; text: string | null } | { state: 'failed' }

const HELD_CHARS = 4_000_000
const held = new Map<string, string | null>()
let heldChars = 0

const costOf = (source: string, text: string | null) => source.length + (text?.length ?? 0)

function drop(source: string) {
  const text = held.get(source)
  if (text === undefined) return
  held.delete(source)
  heldChars -= costOf(source, text)
}

function hold(source: string, text: string | null) {
  drop(source)
  held.set(source, text)
  heldChars += costOf(source, text)
  for (const oldest of held.keys()) {
    if (heldChars <= HELD_CHARS) return
    drop(oldest)
  }
}

function firstRead(source: string, key: string): Read & { key: string } {
  const text = held.get(source)
  return text === undefined ? { state: 'loading', key: '' } : { state: 'read', text, key }
}

function PayloadSide({
  chatId,
  label,
  blobRef,
}: {
  chatId: string
  label: string
  blobRef: string
}) {
  const [attempt, setAttempt] = useState(0)
  const hostId = useChatHost(chatId)
  const source = `${hostId}#${chatId}#${blobRef}`
  const key = `${source}#${attempt}`
  const [read, setRead] = useState(() => firstRead(source, key))
  const settled = read.key === key

  useEffect(() => {
    if (!hostId || settled) return
    const controller = new AbortController()
    readBlob(hostId, chatId, blobRef, controller.signal).then(
      (text) => {
        hold(source, text)
        setRead({ state: 'read', text, key })
      },
      () => {
        if (!controller.signal.aborted) setRead({ state: 'failed', key })
      },
    )
    return () => controller.abort()
  }, [hostId, chatId, blobRef, source, key, settled])

  const current: Read = read.key === key ? read : { state: 'loading' }
  return (
    <div className="payload-side">
      <p className="payload-label">{label}</p>
      {current.state === 'loading' ? (
        <p className="payload-status">Loading…</p>
      ) : current.state === 'failed' ? (
        <p className="payload-status">
          Couldn’t load this.{' '}
          <button type="button" className="payload-retry" onClick={() => setAttempt((n) => n + 1)}>
            Try again
          </button>
        </p>
      ) : current.text === null ? (
        <p className="payload-status">No longer available</p>
      ) : (
        <pre data-selectable>
          <code>{payloadText(current.text)}</code>
        </pre>
      )}
    </div>
  )
}

export function ToolPayload({
  chatId,
  inputRef,
  resultRef,
}: {
  chatId: string
  inputRef?: string
  resultRef?: string
}) {
  return (
    <div className="payload" data-testid="agent-tool-payload">
      {inputRef && (
        <PayloadSide key={inputRef} chatId={chatId} label="Request" blobRef={inputRef} />
      )}
      {resultRef && (
        <PayloadSide key={resultRef} chatId={chatId} label="Result" blobRef={resultRef} />
      )}
    </div>
  )
}
