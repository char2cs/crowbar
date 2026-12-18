import type { CodeLine } from '@/features/agent/composer/code/code-line'
import type { RequestView } from '@/features/agent/composer/choice/flow/request-view'
import { Visible } from '@/features/agent/composer/field/visible'

const countTone = (code: CodeLine[], tone: CodeLine['tone']) =>
  code.filter((line) => line.tone === tone).length

function ChangeCounts({ code }: { code: CodeLine[] }) {
  const added = countTone(code, 'add')
  const removed = countTone(code, 'del')
  if (added + removed === 0) return null
  return (
    <>
      {' '}
      <span className="rq-add rq-mono">+{added}</span>{' '}
      <span className="rq-del rq-mono">−{removed}</span>
    </>
  )
}

export function ChoiceRequestHead({ view }: { view: RequestView }) {
  if (!view.server && !view.head) return null
  return (
    <span className="rq-sub" data-testid="agent-choice-detail">
      <span className="rq-mono">
        {view.server && (
          <>
            <Visible text={view.server} />
            {' · '}
          </>
        )}
        {view.head && <Visible text={view.head} />}
      </span>
      <ChangeCounts code={view.code} />
    </span>
  )
}
