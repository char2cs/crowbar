import { Fragment } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/visible.tsx
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { visibleParts } from '@/features/agent/composer/choice/ask/ask-request'
import { positioned } from '@/features/agent/composer/handle/positioned'
=======
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { visibleParts } from '@/features/agent/composer/choice/ask/ask-request'
import { positioned } from '@/features/agent/composer/handle/positioned'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/field/visible.tsx

export function Visible({ text }: { text: string }) {
  return positioned(visibleParts(text)).map(({ position, item }) => (
    <Fragment key={position}>
      {item.escaped ? (
        <WithTooltip
          content="A character that does not draw"
          trigger={<span className="choice-escape">{item.text}</span>}
        />
      ) : (
        item.text
      )}
    </Fragment>
  ))
}
