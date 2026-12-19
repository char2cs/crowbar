import type { CodeLine } from '@/features/agent/composer/code/code-line'
import type { RequestView } from '@/features/agent/composer/choice/flow/request-view'
import { foldCode, showAllLabel } from '@/features/agent/composer/choice/ask/ask-request'
import { positioned } from '@/features/agent/composer/handle/positioned'
import { Visible } from '@/features/agent/composer/field/visible'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'

const SIGN: Record<NonNullable<CodeLine['tone']>, string> = { del: '−', add: '+', ctx: '' }
const SHELL_JOINERS = /( && | \|\| )/

interface ArgRow {
  key: string
  lines: CodeLine[]
}

interface BodyProps {
  shown: CodeLine[]
  view: RequestView
  expanded: boolean
}

function argRows(code: CodeLine[]): ArgRow[] {
  const starts = code.flatMap((line, index) =>
    line.key !== undefined || index === 0 ? [index] : [],
  )
  return starts.map((start, row) => ({
    key: code[start].key ?? '',
    lines: code.slice(start, starts[row + 1]),
  }))
}

function Cut({ line }: { line: CodeLine }) {
  return line.cut ? <span className="choice-request-cut">…</span> : null
}

function Lines({ lines }: { lines: CodeLine[] }) {
  return positioned(lines).map(({ position, item }) => (
    <span key={position}>
      {position > 0 && '\n'}
      <Visible text={item.text} />
      <Cut line={item} />
    </span>
  ))
}

function Command({ line }: { line: CodeLine }) {
  return positioned(line.text.split(SHELL_JOINERS)).map(({ position, item }) =>
    position % 2 === 1 ? (
      <span key={position} className="rq-op">
        {item}
      </span>
    ) : (
      <Visible key={position} text={item} />
    ),
  )
}

function Marked({ line }: { line: CodeLine }) {
  if (!line.mark) return <Visible text={line.text} />
  const [from, to] = line.mark
  return (
    <>
      <Visible text={line.text.slice(0, from)} />
      <mark>
        <Visible text={line.text.slice(from, to)} />
      </mark>
      <Visible text={line.text.slice(to)} />
    </>
  )
}

function ArgsBody({ shown, expanded }: Omit<BodyProps, 'view'>) {
  return (
    <div className="rq-args" data-expanded={expanded || undefined}>
      {positioned(argRows(shown)).map(({ position, item }) => (
        <div key={position} className="rq-arg">
          <span className="rq-arg-key">{item.key}</span>
          <span>
            <Lines lines={item.lines} />
          </span>
        </div>
      ))}
    </div>
  )
}

function DiffLine({ line }: { line: CodeLine }) {
  return (
    <div className="rq-ln" data-tone={line.tone}>
      <span className="rq-ln-n" aria-hidden="true">
        {line.n}
      </span>
      <span className="rq-ln-sign" aria-hidden="true">
        {line.tone && SIGN[line.tone]}
      </span>
      <span className="rq-ln-text">
        <Marked line={line} />
        <Cut line={line} />
      </span>
    </div>
  )
}

function DiffBody({ shown, expanded }: Omit<BodyProps, 'view'>) {
  return (
    <div
      className="rq-diff"
      data-expanded={expanded || undefined}
      tabIndex={expanded ? 0 : undefined}
    >
      {positioned(shown).map(({ position, item }) => (
        <DiffLine key={position} line={item} />
      ))}
    </div>
  )
}

function ShellBody({ shown, view, expanded }: BodyProps) {
  return (
    <pre
      className="choice-request-code"
      data-shell={view.shell || undefined}
      data-expanded={expanded || undefined}
      tabIndex={expanded ? 0 : undefined}
    >
      <span>
        {positioned(shown).map(({ position, item }) => (
          <span key={position}>
            {position > 0 && '\n'}
            {view.shell ? <Command line={item} /> : <Visible text={item.text} />}
            <Cut line={item} />
          </span>
        ))}
        {'\n'}
      </span>
    </pre>
  )
}

function CodeBody({ shown, view, expanded }: BodyProps) {
  if (view.server) return <ArgsBody shown={shown} expanded={expanded} />
  if (shown.some((line) => line.tone)) return <DiffBody shown={shown} expanded={expanded} />
  return <ShellBody shown={shown} view={view} expanded={expanded} />
}

export function ChoiceRequest({
  view,
  expanded,
  onExpand,
}: {
  view: RequestView
  expanded: boolean
  onExpand: () => void
}) {
  const folded = foldCode(view.code)
  const shown = expanded ? view.code : folded.lines
  const more = !expanded && (folded.moreLines > 0 || folded.moreChars > 0)
  return (
    <div className="choice-request" data-testid="agent-choice-request">
      {view.code.length > 0 && <CodeBody shown={shown} view={view} expanded={expanded} />}
      {view.markdown && (
        <div className="choice-request-markdown">
          <MarkdownMessageStatic variant="chat">{view.markdown}</MarkdownMessageStatic>
        </div>
      )}
      {more && (
        <button type="button" className="choice-request-more" onClick={onExpand}>
          {showAllLabel(view.code, folded)}
        </button>
      )}
      {view.note && (
        <span className="choice-request-note">
          <Visible text={view.note} />
        </span>
      )}
    </div>
  )
}
