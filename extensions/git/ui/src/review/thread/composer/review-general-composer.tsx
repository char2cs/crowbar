import { useId, useState } from 'react'
import type { NewThreadInput } from '@/review/thread/input/new-thread-input'
import { Button } from '@/review/control/basic/button'
import { onSubmitChord } from './on-submit-chord'
import { useGuardedRun } from './use-guarded-run'

const GENERAL_ROWS = 3

const GENERAL_THREAD: Omit<NewThreadInput, 'body'> = {
  filePath: '',
  line: 0,
  startLine: 0,
  endLine: 0,
  side: 'new',
}

interface ReviewGeneralComposerProps {
  postThread(input: NewThreadInput): Promise<boolean>
  error: string | null
}

export function ReviewGeneralComposer({ postThread, error }: ReviewGeneralComposerProps) {
  const [body, setBody] = useState('')
  const { busy, run } = useGuardedRun()
  const inputId = useId()
  const trimmed = body.trim()

  const post = async () => {
    const posted = await postThread({ ...GENERAL_THREAD, body: trimmed })
    if (posted) setBody('')
  }
  const submit = () => {
    if (trimmed) void run(post)
  }

  return (
    <section aria-label="Leave a comment" className="rv-card rv-general-composer">
      <label htmlFor={inputId} className="rv-heading-sm">
        Leave a comment
      </label>
      <textarea
        id={inputId}
        rows={GENERAL_ROWS}
        className="rv-textarea"
        placeholder="Agents working on this branch pick this up on their own."
        value={body}
        onChange={(event) => setBody(event.target.value)}
        onKeyDown={(event) => onSubmitChord(event, submit)}
      />
      <div className="rv-composer-footer">
        {error && <span className="rv-error">{error}</span>}
        <Button size="sm" pill disabled={!trimmed || busy} onClick={submit}>
          Comment
        </Button>
      </div>
    </section>
  )
}
