import type { ComponentProps, ReactNode } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import { AnimatePresence, domAnimation, LazyMotion, m } from 'framer-motion'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { reasoningHeadline } from '@/features/agent/activity/lib/reasoning-headline'
import { formatClock, useTextClock } from '@/features/agent/activity/lib/text-clock'
import { LiveHeading } from '@/features/agent/activity/live/live-heading'
import { RotatingVerb } from '@/features/agent/activity/live/rotating-verb'
import { PhoneLine, waitsForAnswer } from '@/features/agent/activity/live/phone-line'
import { useWorkBlock } from '@/features/agent/hooks/use-work-block'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import type { WorkingLineProps } from '@/features/agent/activity/working-line-props'
import { FAMILY_ICONS } from '@/features/agent/transcript/lib/family-icons'
import { toolLabel } from '@/features/agent/transcript/lib/tool-label'
import { WorkMembers } from '@/features/agent/transcript/rows/work/work-members'
import { TerminalIcon } from '@/features/agent/agent-icons'
import { isPhone } from '@/lib/shell/platform'

const ICON_PX = 12
const SHOWN = { height: 'auto', opacity: 1 }
const GONE = { height: 0, opacity: 0 }
const EASE = { duration: 0.18, ease: 'easeInOut' } as const
type OpenWork = NonNullable<WorkingLineProps['openWork']>

const NO_WORK = { chatId: '', id: '', members: [] as string[] }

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

function LiveLine({ tool, text }: { tool?: ToolItem; text?: string }) {
  const label = tool && !text ? toolLabel(tool) : undefined
  const Icon = (label && tool && FAMILY_ICONS[tool.family]) || TerminalIcon
  return (
    <span className="live">
      <Icon size={ICON_PX} />
      <LiveHeading>{text ?? label?.verb ?? <RotatingVerb />}</LiveHeading>
      {label?.subject && <code>{label.subject.display}</code>}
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

function WideLines({ facts, text, live }: ComponentProps<typeof PhoneLine>) {
  return (
    <>
      {facts.working && <Header since={facts.since} />}
      <Leaving shown={live}>
        <LiveLine tool={facts.activeTool} text={text} />
      </Leaving>
    </>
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
  const touch = isPhone()
  const answering = touch && waitsForAnswer(props)
  const elsewhere = !answering && waitsElsewhere(props, thought?.headline)
  const nothingToShow = !live && !openWork && elsewhere
  const body = live && text === thought?.headline ? thought?.body : undefined
  const fold = touch ? undefined : openWork

  return (
    <LazyMotion features={domAnimation}>
      <Leaving as={m.div} shown={(working || !!connecting) && !nothingToShow}>
        <div
          className="activity"
          data-testid="agent-activity-strip"
          data-row-id={fold?.id}
          data-touch={touch || undefined}
        >
          <LiveToggle openWork={fold}>
            {touch ? (
              <PhoneLine facts={props} text={text} live={live} />
            ) : (
              <WideLines facts={props} text={text} live={live} />
            )}
          </LiveToggle>
          <Leaving as={m.div} shown={!!body}>
            <p className="reasoning-subtitle" data-testid="agent-reasoning">
              {body}
            </p>
          </Leaving>
          {fold && <LiveFold key={fold.id} openWork={fold} />}
        </div>
      </Leaving>
    </LazyMotion>
  )
}
