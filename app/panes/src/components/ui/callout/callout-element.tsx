'use client'

import * as React from 'react'

import { useCalloutEmojiPicker } from '@platejs/callout/react'
import { useEmojiDropdownMenuState } from '@platejs/emoji/react'
import { PlateElement } from 'platejs/react'

import { Button } from '@/components/ui/button/button'

import { CalloutBody, EMOJI_FONT_FAMILY, calloutClassName } from './callout-body'
import { EmojiPicker } from '../emoji/emoji-picker'
import { EmojiPopover } from '../emoji/emoji-popover'

const ICON_STYLE = { fontFamily: EMOJI_FONT_FAMILY }
const DEFAULT_ICON = '💡'

function useCalloutEmoji() {
  const { emojiPickerState, isOpen, setIsOpen } = useEmojiDropdownMenuState({
    closeOnSelect: true,
  })
  const { emojiToolbarDropdownProps, props: calloutProps } = useCalloutEmojiPicker({
    isOpen,
    setIsOpen,
  })
  const picker = <EmojiPicker {...emojiPickerState} {...calloutProps} />

  return { emojiToolbarDropdownProps, picker }
}

function CalloutIcon({ icon }: { icon: string | undefined }) {
  const { emojiToolbarDropdownProps, picker } = useCalloutEmoji()
  const control = (
    <Button
      variant="ghost"
      className="size-6 select-none p-1 text-[length:calc(18px*var(--app-ui-scale))] hover:bg-muted-foreground/15"
      style={ICON_STYLE}
      contentEditable={false}
    >
      {icon || DEFAULT_ICON}
    </Button>
  )

  return (
    <EmojiPopover {...emojiToolbarDropdownProps} control={control}>
      {picker}
    </EmojiPopover>
  )
}

export function CalloutElement({
  attributes,
  children,
  className,
  ...props
}: React.ComponentProps<typeof PlateElement>) {
  const icon = props.element.icon as string | undefined
  const backgroundColor = props.element.backgroundColor as React.CSSProperties['backgroundColor']
  const elementAttributes = { ...attributes, 'data-plate-open-context-menu': true }

  return (
    <PlateElement
      className={calloutClassName(className)}
      style={{ backgroundColor }}
      attributes={elementAttributes}
      {...props}
    >
      <CalloutBody icon={icon} iconSlot={<CalloutIcon icon={icon} />}>
        {children}
      </CalloutBody>
    </PlateElement>
  )
}
