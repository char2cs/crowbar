'use client'

import * as React from 'react'

import type { TLinkElement } from 'platejs'

import { type UseVirtualFloatingOptions, flip, offset } from '@platejs/floating'
import { getLinkAttributes } from '@platejs/link'
import {
  type LinkFloatingToolbarState,
  FloatingLinkUrlInput,
  useFloatingLinkEdit,
  useFloatingLinkEditState,
  useFloatingLinkInsert,
  useFloatingLinkInsertState,
} from '@platejs/link/react'
import { cva } from 'class-variance-authority'
import { ArrowSquareOutIcon, LinkBreakIcon, LinkIcon, TextTIcon } from '@phosphor-icons/react'
import { KEYS } from 'platejs'
import { useEditorRef, useEditorSelection, useFormInputProps, usePluginOption } from 'platejs/react'

import { buttonVariants } from '@/components/ui/button/button-variants'
import { Separator } from '@/components/ui/decoration/separator'
import { handleMarkdownAnchorClick, useLinkWorkspace } from '@/lib/markdown/markdown-link'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

const GHOST = 'ghost'
const ICON_SIZE = 18
const OFFSET_PX = 8
const FLIP_PADDING_PX = 12
const FALLBACK_PLACEMENTS: ('bottom-end' | 'top-start' | 'top-end')[] = [
  'bottom-end',
  'top-start',
  'top-end',
]

const popoverVariants = cva(
  'z-50 w-auto rounded-md border bg-popover p-1 text-popover-foreground shadow-md outline-hidden',
)

const inputVariants = cva(
  'flex h-[28px] w-full rounded-md border-none bg-transparent px-1.5 py-1 text-base placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-transparent md:text-sm',
)

const ghostSmall = () => buttonVariants({ size: 'sm', variant: GHOST })

function stopMouseOver(event: Event) {
  event.stopPropagation()
}

function swallowMouseOver(node: HTMLAnchorElement | null) {
  if (!node) return

  node.addEventListener('mouseover', stopMouseOver)

  return () => node.removeEventListener('mouseover', stopMouseOver)
}

function LinkOpenButton() {
  const editor = useEditorRef()
  const wsId = useLinkWorkspace()
  const entry = editor.api.node<TLinkElement>({ match: { type: editor.getType(KEYS.link) } })
  const attributes = entry ? getLinkAttributes(editor, entry[0]) : {}

  useEditorSelection()

  return (
    <a
      {...attributes}
      ref={swallowMouseOver}
      href={attributes.href}
      className={ghostSmall()}
      onClick={(e) => handleMarkdownAnchorClick(e, attributes.href, wsId)}
      aria-label="Open link in a new tab"
      target="_blank"
    >
      <ArrowSquareOutIcon size={ICON_SIZE} />
    </a>
  )
}

function useLinkFloatingOptions(): UseVirtualFloatingOptions {
  const activeCommentId = usePluginOption({ key: KEYS.comment }, 'activeId')
  const activeSuggestionId = usePluginOption({ key: KEYS.suggestion }, 'activeId')

  return React.useMemo(
    () => ({
      middleware: [
        offset(OFFSET_PX),
        flip({ fallbackPlacements: FALLBACK_PLACEMENTS, padding: FLIP_PADDING_PX }),
      ],
      placement: activeSuggestionId || activeCommentId ? 'top-start' : 'bottom-start',
    }),
    [activeCommentId, activeSuggestionId],
  )
}

type LinkInputPanelProps = {
  inputProps: ReturnType<typeof useFormInputProps>
  textInputProps: React.InputHTMLAttributes<HTMLInputElement>
}

function LinkInputPanel({ inputProps, textInputProps }: LinkInputPanelProps) {
  return (
    <div className="flex w-[330px] flex-col" {...inputProps}>
      <div className="flex items-center">
        <div className="flex items-center pr-1 pl-2 text-muted-foreground">
          <LinkIcon className="size-4" />
        </div>

        <FloatingLinkUrlInput
          {...LITERAL_TEXT}
          className={inputVariants()}
          placeholder="Paste link"
          data-plate-focus
        />
      </div>
      <Separator className="my-1" />
      <div className="flex items-center">
        <div className="flex items-center pr-1 pl-2 text-muted-foreground">
          <TextTIcon className="size-4" />
        </div>
        <input
          className={inputVariants()}
          placeholder="Text to display"
          data-plate-focus
          {...textInputProps}
        />
      </div>
    </div>
  )
}

type LinkActionsProps = {
  editButtonProps: React.ButtonHTMLAttributes<HTMLButtonElement>
  unlinkButtonProps: React.ButtonHTMLAttributes<HTMLButtonElement>
}

function LinkActions({ editButtonProps, unlinkButtonProps }: LinkActionsProps) {
  return (
    <div className="box-content flex items-center">
      <button className={ghostSmall()} type="button" {...editButtonProps}>
        Edit link
      </button>

      <Separator orientation="vertical" />

      <LinkOpenButton />

      <Separator orientation="vertical" />

      <button className={ghostSmall()} type="button" {...unlinkButtonProps}>
        <LinkBreakIcon size={ICON_SIZE} />
      </button>
    </div>
  )
}

export function LinkFloatingToolbar({ state }: { state?: LinkFloatingToolbarState }) {
  const floatingOptions = { ...useLinkFloatingOptions(), ...state?.floatingOptions }
  const insertState = useFloatingLinkInsertState({ ...state, floatingOptions })
  const {
    hidden,
    props: insertProps,
    ref: insertRef,
    textInputProps,
  } = useFloatingLinkInsert(insertState)
  const editState = useFloatingLinkEditState({ ...state, floatingOptions })
  const edit = useFloatingLinkEdit(editState)
  const inputProps = useFormInputProps({ preventDefaultOnEnterKeydown: true })

  if (hidden) return null

  const input = <LinkInputPanel inputProps={inputProps} textInputProps={textInputProps} />
  const editContent = editState.isEditing ? (
    input
  ) : (
    <LinkActions
      editButtonProps={edit.editButtonProps}
      unlinkButtonProps={edit.unlinkButtonProps}
    />
  )

  return (
    <>
      <div ref={insertRef} className={popoverVariants()} {...insertProps}>
        {input}
      </div>

      <div ref={edit.ref} className={popoverVariants()} {...edit.props}>
        {editContent}
      </div>
    </>
  )
}
