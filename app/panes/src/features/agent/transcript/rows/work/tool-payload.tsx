import { useEffect, useState } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/transcript/rows/tool-payload.tsx
import { readBlob } from '@/features/agent/api/chat/agent-chat-reads'
import { payloadCache } from '@/features/agent/transcript/lib/payload/payload-cache'
import { payloadText } from '@/features/agent/transcript/lib/payload/payload-text'
import { useChatHost } from '@/lib/host/host-resolve'
=======
import { readBlob } from '@/features/agent/api/chat/agent-chat-reads'
import { payloadCache } from '@/features/agent/transcript/lib/payload/payload-cache'
import { payloadText } from '@/features/agent/transcript/lib/payload/payload-text'
import { useChatHost } from '@/lib/host/host-resolve'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/rows/work/tool-payload.tsx

type Read = { state: 'loading' } | { state: 'read'; text: string | null } | { state: 'failed' }

type KeyedRead = Read & { key: string }

const LOADING: Read = { state: 'loading' }
const FAILED: Read = { state: 'failed' }
const STATUS_CLASS = 'payload-status'

interface PayloadRequest {
  hostId: string
  chatId: string
  blobRef: string
  source: string
  key: string
  signal: AbortSignal
  setRead: (read: KeyedRead) => void
}

function firstRead(source: string, key: string): KeyedRead {
  const text = payloadCache.get(source)
  return text === undefined ? { ...LOADING, key: '' } : { state: 'read', text, key }
}

function loadPayload(request: PayloadRequest): void {
  const { hostId, chatId, blobRef, source, key, signal, setRead } = request
  readBlob(hostId, chatId, blobRef, signal).then(
    (text) => {
      payloadCache.hold(source, text)
      setRead({ state: 'read', text, key })
    },
    () => {
      if (!signal.aborted) setRead({ ...FAILED, key })
    },
  )
}

function usePayload(chatId: string, blobRef: string, attempt: number): Read {
  const hostId = useChatHost(chatId)
  const source = `${hostId}#${chatId}#${blobRef}`
  const key = `${source}#${attempt}`
  const [read, setRead] = useState(() => firstRead(source, key))
  const settled = read.key === key

  useEffect(() => {
    if (!hostId || settled) return
    const controller = new AbortController()
    loadPayload({ hostId, chatId, blobRef, source, key, signal: controller.signal, setRead })
    return () => controller.abort()
  }, [hostId, chatId, blobRef, source, key, settled])

  return settled ? read : LOADING
}

function PayloadBody({ current, retry }: { current: Read; retry: () => void }) {
  if (current.state === 'loading') return <p className={STATUS_CLASS}>Loading…</p>
  if (current.state === 'failed') {
    return (
      <p className={STATUS_CLASS}>
        Couldn’t load this.{' '}
        <button type="button" className="payload-retry" onClick={retry}>
          Try again
        </button>
      </p>
    )
  }
  if (current.text === null) return <p className={STATUS_CLASS}>No longer available</p>
  return (
    <pre data-selectable>
      <code>{payloadText(current.text)}</code>
    </pre>
  )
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
  const current = usePayload(chatId, blobRef, attempt)
  return (
    <div className="payload-side">
      <p className="payload-label">{label}</p>
      <PayloadBody current={current} retry={() => setAttempt((n) => n + 1)} />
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
