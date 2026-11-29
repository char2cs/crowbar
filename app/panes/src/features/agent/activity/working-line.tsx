import { useEffect, useState, type ReactNode } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import { AnimatePresence, domAnimation, LazyMotion, m } from 'framer-motion'
import { FlickerSpinner } from '@/components/ui/flicker-spinner'
import { reasoningHeadline } from '@/features/agent/activity/lib/reasoning-headline'
import { formatClock, useTextClock } from '@/features/agent/activity/lib/text-clock'
import { VERB_ROTATION_MS, verbAt } from '@/features/agent/activity/lib/verbs'
import { useWorkBlock } from '@/features/agent/hooks/use-work-block'
import type { ToolItem } from '@/features/agent/stores/lib/transcript-items'
import { FAMILY_ICONS } from '@/features/agent/transcript/lib/family-icons'
import { toolLabel } from '@/features/agent/transcript/lib/tool-label'
import { WorkMembers } from '@/features/agent/transcript/rows/work-members'
import { TerminalIcon } from '@/features/agent/shared/agent-icons'

const ICON_PX = 12
const SHOWN = { height: 'auto', opacity: 1 }
const GONE = { height: 0, opacity: 0 }
const EASE = { duration: 0.18, ease: 'easeInOut' } as const
const NO_WORK = { chatId: '', id: '', members: [] as string[] }

interface OpenWork {
  chatId: string
  id: string
  members: string[]
  earlier?: string[]
}

export interface WorkingLineProps {
  working: boolean
  since?: string
  compacting?: boolean
  asking?: boolean
  stopping?: boolean
  activeTodo?: string
  activeTool?: ToolItem
  agents?: number
  reasoning?: string
  streaming?: boolean
  connecting?: string
  openWork?: OpenWork
}

const workingFor = (seconds: number) => `Working for ${formatClock(seconds)}`

function overrideOf(p: WorkingLineProps): string | undefined {
  if (p.stopping) return 'Stopping…'
  return p.working ? undefined : p.connecting
}

const waitsElsewhere = (p: WorkingLineProps, thought: string | undefined) => {
  const agentsAlone = !!p.agents && !p.activeTool && !thought
  return !!(p.asking || p.compacting || agentsAlone)
}

function liveLineOf(p: WorkingLineProps, thought: string | undefined) {
  if (p.stopping) return true
  if (p.streaming || p.activeTodo) return false
  return !waitsElsewhere(p, thought)
}

function RotatingVerb() {
  const [tick, setTick] = useState(0)
  useEffect(() => {
    const timer = window.setInterval(() => setTick((n) => n + 1), VERB_ROTATION_MS)
    return () => window.clearInterval(timer)
  }, [])
  return (
    <>
      <span className="sr-only">Working</span>
      <span aria-hidden="true">{`${verbAt(tick)}…`}</span>
    </>
  )
}

function Heading({ children }: { children: ReactNode }) {
  return (
    <span className="verb" data-testid="agent-working-heading" aria-live="polite">
      {children}
    </span>
  )
}

function LiveLine({ tool, text }: { tool?: ToolItem; text?: string }) {
  const label = tool && !text ? toolLabel(tool) : undefined
  const Icon = (label && tool && FAMILY_ICONS[tool.family]) || TerminalIcon
  return (
    <span className="live">
      <Icon size={ICON_PX} />
      <Heading>{text ?? label?.verb ?? <RotatingVerb />}</Heading>
      {label?.subject && <code title={label.subject.full}>{label.subject.display}</code>}
    </span>
  )
}

function Header({ since }: { since?: string }) {
  const clockRef = useTextClock(since, workingFor)
  return (
    <span className="hd">
      <FlickerSpinner className="size-4" />
      <span key={since ?? ''} ref={clockRef}>
        Working
      </span>
    </span>
  )
}

function Leaving(props: {
  shown: boolean
  as?: typeof m.div | typeof m.span
  children: ReactNode
}) {
  const { shown, as: Slot = m.span, children } = props
  return (
    <AnimatePresence initial={false}>
      {shown && (
        <Slot
          key="slot"
          className="leaving-slot"
          initial={false}
          animate={SHOWN}
          exit={GONE}
          transition={EASE}
        >
          {children}
        </Slot>
      )}
    </AnimatePresence>
  )
}

function LiveToggle({ openWork, children }: { openWork?: OpenWork; children: ReactNode }) {
  const block = openWork ?? NO_WORK
  const { open, toggle } = useWorkBlock(block.chatId, block, 'live')
  return (
    <button
      type="button"
      className="live-toggle"
      disabled={!openWork}
      aria-expanded={openWork ? (open ?? false) : undefined}
      onClick={toggle}
    >
      <span className="live-lines">{children}</span>
      {openWork && <CaretRightIcon size={ICON_PX} className="work-caret" />}
    </button>
  )
}

function LiveFold({ openWork }: { openWork: OpenWork }) {
  const { chatId, members } = openWork
  const { open, mounted } = useWorkBlock(chatId, openWork, 'live')
  return (
    <div className="work-group-fold" data-open={open || undefined}>
      <div>{mounted && <WorkMembers chatId={chatId} members={members} />}</div>
    </div>
  )
}

export function WorkingLine(props: WorkingLineProps) {
  const { working, connecting, openWork } = props
  const thought = props.reasoning ? reasoningHeadline(props.reasoning) : undefined
  const override = overrideOf(props)
  const text = override ?? (props.activeTool ? undefined : thought?.headline || undefined)
  const live = liveLineOf(props, thought?.headline)
  const idle = !working && !connecting
  const nothingToShow = !live && !openWork && waitsElsewhere(props, thought?.headline)
  const body = live && text === thought?.headline ? thought?.body : undefined

  return (
    <LazyMotion features={domAnimation}>
      <Leaving as={m.div} shown={!idle && !nothingToShow}>
        <div className="activity" data-testid="agent-activity-strip" data-row-id={openWork?.id}>
          <LiveToggle openWork={openWork}>
            {working && <Header since={props.since} />}
            <Leaving shown={live}>
              <LiveLine tool={props.activeTool} text={text} />
            </Leaving>
          </LiveToggle>
          <Leaving as={m.div} shown={!!body}>
            <p className="reasoning-subtitle" data-testid="agent-reasoning">
              {body}
            </p>
          </Leaving>
          {openWork && <LiveFold key={openWork.id} openWork={openWork} />}
        </div>
      </Leaving>
    </LazyMotion>
  )
}
