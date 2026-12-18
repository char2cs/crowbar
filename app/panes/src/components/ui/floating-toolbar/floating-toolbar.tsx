'use client'

import * as React from 'react'

import {
  type FloatingToolbarState,
  type UseVirtualFloatingOptions,
  flip,
  offset,
  useFloatingToolbar,
  useFloatingToolbarState,
} from '@platejs/floating'
import { KEYS } from 'platejs'
import { useComposedRef, useEditorId, useEventEditorValue, usePluginOption } from 'platejs/react'

import { usePageHasKeyboard } from '@/hooks/use-page-has-keyboard'
import { cn } from '@/lib/styling/class-names'

import { Toolbar } from '../toolbar/toolbar'

const TOOLBAR_CLASS = cn(
  'absolute z-40 overflow-x-auto whitespace-nowrap rounded-md border border-border bg-popover p-1 text-popover-foreground opacity-100 shadow-md print:hidden',
  'max-w-[80vw]',
)
const OFFSET_PX = 12
const FLIP_PADDING_PX = 12
const FLOATING_OPTIONS: UseVirtualFloatingOptions = {
  middleware: [
    offset(OFFSET_PX),
    flip({
      fallbackPlacements: ['top-start', 'top-end', 'bottom-start', 'bottom-end'],
      padding: FLIP_PADDING_PX,
    }),
  ],
  placement: 'top',
}

export function FloatingToolbar({
  children,
  className,
  state,
  ...props
}: React.ComponentProps<typeof Toolbar> & {
  state?: FloatingToolbarState
}) {
  const editorId = useEditorId()
  const focusedEditorId = useEventEditorValue('focus')
  const isFloatingLinkOpen = !!usePluginOption({ key: KEYS.link }, 'mode')
  const pageHasKeyboard = usePageHasKeyboard()

  const hideToolbar = isFloatingLinkOpen || !pageHasKeyboard
  const floatingToolbarState = useFloatingToolbarState({
    editorId,
    focusedEditorId,
    hideToolbar,
    ...state,
    floatingOptions: { ...FLOATING_OPTIONS, ...state?.floatingOptions },
  })

  const {
    clickOutsideRef,
    hidden,
    props: rootProps,
    ref: floatingRef,
  } = useFloatingToolbar(floatingToolbarState)
  const ref = useComposedRef<HTMLDivElement>(props.ref, floatingRef)

  if (hidden) return null

  return (
    <div ref={clickOutsideRef}>
      <Toolbar {...props} {...rootProps} ref={ref} className={cn(TOOLBAR_CLASS, className)}>
        {children}
      </Toolbar>
    </div>
  )
}
