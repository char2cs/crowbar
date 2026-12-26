import { createElement, useImperativeHandle, useRef } from 'react'
import type { ChatMarkdownEditorProps } from '@/features/agent/composer/plate/editor/chat-markdown-editor-props'
import type { ShapeOrigin } from '@/features/agent/composer/plate/shape/shape-origin'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'

const shapeOf = (text: string): ComposerShape => ({
  empty: text.trim() === '',
  slashQuery: text.startsWith('/') ? (text.slice(1).split('\n')[0] ?? '') : null,
  mentionQuery: /(?:^|\s)@([^\s@]*)$/.exec(text)?.[1] ?? null,
})

export function TextareaComposerEditor({
  ariaLabel,
  placeholder,
  expanded,
  controls,
  onShapeChange,
  onKeyDown,
  ref,
}: ChatMarkdownEditorProps) {
  const box = useRef<HTMLTextAreaElement>(null)
  const write = (text: string, origin: ShapeOrigin) => {
    if (box.current) box.current.value = text
    onShapeChange(shapeOf(text), origin)
  }
  const load = (text: string) => write(text, 'load')
  const append = (markdown: string) => write(`${box.current?.value ?? ''}${markdown}`, 'edit')
  const typed = () => box.current?.value.trimEnd() ?? ''
  useImperativeHandle(ref, () => ({
    insertAttachmentMarkdown: append,
    insertPendingImage: (objectUrl: string, alt: string) => append(`![${alt}](${objectUrl})`),
    settlePendingImage: () => {},
    getMarkdown: () => box.current?.value ?? '',
    setMarkdown: load,
    completeMention: (text: string) =>
      write(
        typed().replace(/@[^\s@]*$/, () => text),
        'edit',
      ),
    insertTrigger: (trigger: '@') =>
      write(`${box.current?.value ?? ''}${/\S$/.test(typed()) ? ` ${trigger}` : trigger}`, 'edit'),
    startCommand: () =>
      write(typed().startsWith('/') ? typed() : `/\n\n${typed()}`.trimEnd(), 'edit'),
    completeCommand: (text: string) =>
      write(`${text}${typed().includes('\n') ? typed().slice(typed().indexOf('\n')) : ''}`, 'edit'),
    appendMarkdown: (text: string) =>
      typed() ? write(`${typed()}\n\n${text}`, 'edit') : load(text),
    typeIn: (text: string) => {
      box.current?.focus()
      append(text)
    },
    focus: () => box.current?.focus(),
    holdsFocus: () => document.activeElement === box.current,
    clear: () => load(''),
  }))
  return createElement('textarea', {
    ref: box,
    'aria-label': ariaLabel,
    'aria-expanded': expanded,
    'aria-controls': controls,
    placeholder,
    onChange: (event: { target: { value: string } }) =>
      onShapeChange(shapeOf(event.target.value), 'edit'),
    onKeyDown: (event: { currentTarget: { value: string } }) =>
      onKeyDown(
        event as never,
        () => event.currentTarget.value,
        { atStart: true, atEnd: true },
        shapeOf(event.currentTarget.value),
      ),
  })
}
