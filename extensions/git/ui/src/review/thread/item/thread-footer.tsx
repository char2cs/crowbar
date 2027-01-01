import { ArrowCounterClockwise, CheckCircle } from '@phosphor-icons/react'
import { useState } from 'react'
import { CommentComposer } from '@/review/thread/composer/comment-composer'
import { Button } from '@/review/control/button'
import { useGuardedRun } from '@/review/thread/composer/use-guarded-run'

interface ThreadFooterProps {
  isResolved: boolean
  hasHeader: boolean
  onReply(body: string): Promise<unknown>
  onResolve(): Promise<unknown>
  onReopen(): Promise<unknown>
}

interface ResolveButtonProps {
  isResolved: boolean
  hasHeader: boolean
  busy: boolean
  onResolve(): void
  onReopen(): void
}

function ResolveButton({ isResolved, hasHeader, busy, onResolve, onReopen }: ResolveButtonProps) {
  if (isResolved) {
    return (
      <Button pill size="sm" variant="ghost" disabled={busy} onClick={onReopen}>
        <ArrowCounterClockwise />
        Reopen
      </Button>
    )
  }
  return (
    <Button
      pill
      size="sm"
      variant={hasHeader ? 'outline' : 'default'}
      disabled={busy}
      onClick={onResolve}
    >
      <CheckCircle />
      Resolve
    </Button>
  )
}

function ReplyField({ onOpen }: { onOpen(): void }) {
  return (
    <label className="rv-reply">
      <input
        readOnly
        aria-label="Reply"
        placeholder="Reply…"
        className="rv-input"
        onClick={onOpen}
      />
    </label>
  )
}

export function ThreadFooter({
  isResolved,
  hasHeader,
  onReply,
  onResolve,
  onReopen,
}: ThreadFooterProps) {
  const [isReplying, setIsReplying] = useState(false)
  const { busy, run } = useGuardedRun()

  const reply = async (body: string) => {
    await onReply(body)
    setIsReplying(false)
  }

  if (isReplying) {
    return (
      <CommentComposer
        placeholder="Reply…"
        submitLabel="Reply"
        onSubmit={(body) => void run(() => reply(body))}
        onCancel={() => setIsReplying(false)}
      />
    )
  }
  return (
    <div className="rv-thread-footer">
      {!isResolved && <ReplyField onOpen={() => setIsReplying(true)} />}
      <ResolveButton
        isResolved={isResolved}
        hasHeader={hasHeader}
        busy={busy}
        onResolve={() => void run(onResolve)}
        onReopen={() => void run(onReopen)}
      />
    </div>
  )
}
