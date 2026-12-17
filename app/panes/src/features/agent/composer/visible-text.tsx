import { WithTooltip } from '@/components/ui/with-tooltip'
import { visibleParts } from '@/features/agent/composer/lib/ask-request'

export function Visible({ text }: { text: string }) {
  return visibleParts(text).map((part, i) =>
    part.escaped ? (
      // react-doctor-disable-next-line no-array-index-as-key -- parts of one fixed string, never reordered
      <WithTooltip
        key={i}
        content="A character that does not draw"
        trigger={<span className="choice-escape">{part.text}</span>}
      />
    ) : (
      part.text
    ),
  )
}
