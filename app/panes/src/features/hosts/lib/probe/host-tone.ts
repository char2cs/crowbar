import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import { cn } from '@/lib/styling/class-names'

const LABEL: Record<HostDotState, string> = {
  unknown: 'Status unknown',
  probing: 'Checking…',
  up: 'Online',
  down: 'Offline',
  'needs-repair': 'Needs pairing again',
  'update-required': 'Update Crowbar on this host',
  'no-live-stream': 'Online — no live stream',
  'not-available': 'Host not available',
}

export function hostDotLabel(state: HostDotState): string {
  return LABEL[state]
}

const UNREACHABLE: readonly HostDotState[] = [
  'down',
  'needs-repair',
  'update-required',
  'not-available',
]

export function hostIsUnreachable(state: HostDotState): boolean {
  return UNREACHABLE.includes(state)
}

const ONLINE = 'online'
const OFFLINE = 'offline'
const NEEDS_ATTENTION = 'needs-attention'
const UNSETTLED = 'unsettled'

export type HostTone = typeof ONLINE | typeof OFFLINE | typeof NEEDS_ATTENTION | typeof UNSETTLED

const TONE: Record<HostDotState, HostTone> = {
  up: ONLINE,
  'no-live-stream': ONLINE,
  down: OFFLINE,
  'not-available': OFFLINE,
  'needs-repair': NEEDS_ATTENTION,
  'update-required': NEEDS_ATTENTION,
  unknown: UNSETTLED,
  probing: UNSETTLED,
}

export function hostTone(state: HostDotState): HostTone {
  return TONE[state]
}

const TONE_TEXT: Record<HostTone, string> = {
  [ONLINE]:
    'text-success-foreground hover:text-success-foreground dark:text-success dark:hover:text-success',
  [OFFLINE]:
    'text-destructive-foreground hover:text-destructive-foreground dark:text-destructive dark:hover:text-destructive',
  [NEEDS_ATTENTION]:
    'text-warning-foreground hover:text-warning-foreground dark:text-warning dark:hover:text-warning',
  [UNSETTLED]: 'text-muted-foreground hover:text-muted-foreground',
}

export function hostToneText(state: HostDotState, className?: string) {
  return {
    'data-host-state': state,
    'data-host-tone': TONE[state],
    className: cn(className, TONE_TEXT[TONE[state]]),
  }
}
