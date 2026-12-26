'use client'

import * as React from 'react'

import { useLinkToolbarButton, useLinkToolbarButtonState } from '@platejs/link/react'
import { LinkIcon } from '@phosphor-icons/react'

import { ToolbarButton } from '../toolbar/toolbar-button'

export function LinkToolbarButton(props: React.ComponentProps<typeof ToolbarButton>) {
  const state = useLinkToolbarButtonState()
  const { props: buttonProps } = useLinkToolbarButton(state)

  return (
    <ToolbarButton {...props} {...buttonProps} data-plate-focus tooltip="Link">
      <LinkIcon />
    </ToolbarButton>
  )
}
