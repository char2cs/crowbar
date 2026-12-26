import * as React from 'react'

import { SlateElement } from 'platejs/static'

import { CalloutBody, calloutClassName } from './callout-body'

export function CalloutElementStatic({
  attributes,
  children,
  className,
  ...props
}: React.ComponentProps<typeof SlateElement>) {
  const backgroundColor = props.element.backgroundColor as React.CSSProperties['backgroundColor']

  return (
    <SlateElement
      className={calloutClassName(className)}
      style={{ backgroundColor }}
      attributes={attributes}
      {...props}
    >
      <CalloutBody icon={props.element.icon as string | undefined}>{children}</CalloutBody>
    </SlateElement>
  )
}
