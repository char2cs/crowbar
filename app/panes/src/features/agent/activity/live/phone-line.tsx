import type { ReactNode } from 'react'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { formatTimer, useTextClock } from '@/features/agent/activity/lib/text-clock'
import { LiveHeading } from '@/features/agent/activity/live/live-heading'
import { RotatingVerb } from '@/features/agent/activity/live/rotating-verb'
import type { WorkingLineProps } from '@/features/agent/activity/working-line-props'
import { toolLabel } from '@/features/agent/transcript/lib/tool-label'

const WAITING = 'Waiting for your answer'
const WORKING = 'Working'

interface PhoneLineProps {
  facts: WorkingLineProps
  text?: string
  live: boolean
}

interface Doing {
  heading: ReactNode
  subject?: string
}

export function waitsForAnswer({ asking, stopping, working }: WorkingLineProps): boolean {
  return !!asking && !stopping && working
}

function doingOf({ facts, text, live }: PhoneLineProps): Doing {
  if (waitsForAnswer(facts)) return { heading: WAITING }
  if (!live) return { heading: WORKING }
  if (text) return { heading: text }
  if (!facts.activeTool) return { heading: <RotatingVerb /> }
  const { verb, subject } = toolLabel(facts.activeTool)
  return { heading: verb, subject: subject?.display }
}

function Timer({ since }: { since: string }) {
  const clockRef = useTextClock(since, formatTimer)
  return <span key={since} ref={clockRef} className="timer" data-testid="agent-working-timer" />
}

export function PhoneLine(props: PhoneLineProps) {
  const { heading, subject } = doingOf(props)
  const { since, working } = props.facts
  return (
    <span className="phone-line">
      {!waitsForAnswer(props.facts) && <FlickerSpinner className="live-spinner" />}
      <LiveHeading>{heading}</LiveHeading>
      {subject && <code>{subject}</code>}
      {working && since && <Timer since={since} />}
    </span>
  )
}
