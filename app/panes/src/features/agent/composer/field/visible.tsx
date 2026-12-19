import { Fragment } from 'react'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { visibleParts } from '@/features/agent/composer/choice/ask/ask-request'
import { positioned } from '@/features/agent/composer/handle/positioned'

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
