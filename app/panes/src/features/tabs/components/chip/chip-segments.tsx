import type { SlotSegment } from '@/sdk/slot/field/slot-segment'
import type { SlotTone } from '@/sdk/slot/footer/slot-tone'
import { cn } from '@/lib/styling/class-names'

const TONE_CLASS: Record<SlotTone, string> = {
  neutral: '',
  muted: 'text-muted-foreground',
  positive: 'added',
  negative: 'deleted',
  warning: 'text-amber-500',
  accent: 'text-primary',
}

export function renderSegments(segments: SlotSegment[]) {
  let offset = 0
  return segments.map((segment) => {
    const at = offset
    offset += segment.text.length
    return (
      <span key={at} className={cn(TONE_CLASS[segment.tone], segment.mono && 'font-mono')}>
        {segment.text}
      </span>
    )
  })
}
