import { useCallback, useEffect, useImperativeHandle, useMemo, useRef, useState } from 'react'
import { layoutHeight } from '@/lib/styling/layout-size'
import type { DragEvent, KeyboardEvent, RefObject } from 'react'
import { NodeApi, PointApi, RangeApi, type Value } from 'platejs'
import type { PlateEditor } from 'platejs/react'
import { createPlatePlugin, Plate, PlateContent, usePlateEditor } from 'platejs/react'
import {
  insertAttachmentMarkdownInto,
  insertPendingImageInto,
  settlePendingImageInto,
} from '@/features/agent/composer/plate/move/chat-attachment-insert'
import type { CaretEdges } from '@/features/agent/composer/plate/move/caret-edges'
import { ChatComposerChipPlugin } from '@/features/agent/composer/plate/editor/chat-composer-chips'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import {
  blankParagraph,
  chatComposerStructurePlugin,
  createDocumentTitlePlugin,
} from '@/features/agent/composer/plate/shape/chat-composer-structure'
import {
  chatMarkdownToValue,
  chatValueToMarkdown,
} from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ChatMarkdownEditorProps } from '@/features/agent/composer/plate/editor/chat-markdown-editor-props'
import {
  chatUploadSink,
  createChatPastePlugin,
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/chat-markdown-editor.tsx
} from '@/features/agent/composer/plate/editor/chat-paste-plugin'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'
=======
} from '@/features/agent/composer/plate/editor/chat-paste-plugin'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/editor/chat-markdown-editor.tsx
import {
  keepDraft,
  openDraftBox,
  storedDraft,
} from '@/features/agent/composer/draft/persist/draft-persistence'

const SELECT_ALL_KEY = 'a'
const ENTER_KEY = 'Enter'
const FILES_TYPE = 'Files'
const ignore = () => {}
const LOCKED_WRITES = {
  insertAttachmentMarkdown: ignore,
  insertPendingImage: ignore,
  settlePendingImage: ignore,
  setMarkdown: ignore,
  appendMarkdown: ignore,
  completeMention: ignore,
  insertTrigger: ignore,
  startCommand: ignore,
  completeCommand: ignore,
  typeIn: ignore,
  clear: ignore,
} satisfies Partial<ChatMarkdownEditorHandle>

interface KeyRefs {
  document: RefObject<boolean>
  handler: RefObject<ChatMarkdownEditorProps['onKeyDown']>
}

interface KeyLike {
  key: string
  metaKey: boolean
  ctrlKey: boolean
  shiftKey: boolean
  altKey: boolean
  preventDefault(): void
}

function textBeforeCaret(editor: PlateEditor): string {
  const { selection } = editor
  if (!selection || !RangeApi.isCollapsed(selection)) return ''
  const leaf = NodeApi.get(editor, selection.anchor.path)
  return leaf && 'text' in leaf ? String(leaf.text).slice(0, selection.anchor.offset) : ''
}

function mentionBefore(editor: PlateEditor): string | null {
  const before = textBeforeCaret(editor)
  if (!editor.selection || !RangeApi.isCollapsed(editor.selection)) return null
  return /(?:^|\s)@([^\s@]*)$/.exec(before)?.[1] ?? null
}

function shapeOf(editor: PlateEditor): ComposerShape {
  const children = editor.children as Value
  const first = children[0]
  const line = first && 'type' in first && first.type === 'p' ? NodeApi.string(first) : ''
  return {
    empty: children.every(blankParagraph),
    slashQuery: line.startsWith('/') ? line.slice(1) : null,
    mentionQuery: mentionBefore(editor),
  }
}

function focusEnd(editor: PlateEditor) {
  const end = editor.api.end([])
  editor.tf.select(end)
  const box = editor.api.toDOMNode(editor)
  const caret = end && editor.api.toDOMRange({ anchor: end, focus: end })
  if (caret) box?.ownerDocument.getSelection()?.collapse(caret.startContainer, caret.startOffset)
  box?.focus({ preventScroll: true })
}

function loadValue(editor: PlateEditor, value: Value) {
  editor.tf.replaceNodes(value, { at: [], children: true })
  editor.history.undos = []
  editor.history.redos = []
  const end = editor.api.end([])
  if (end) editor.tf.select(end)
}

function selectsAll(event: KeyLike): boolean {
  const modified = event.metaKey || event.ctrlKey
  return modified && !event.shiftKey && !event.altKey && event.key.toLowerCase() === SELECT_ALL_KEY
}

function selectEverything(editor: PlateEditor, event: KeyLike) {
  const docStart = editor.api.start([])
  const docEnd = editor.api.end([])
  if (!docStart || !docEnd) return
  event.preventDefault()
  editor.tf.select({ anchor: docStart, focus: docEnd })
}

function keepsNativeEnter(editor: PlateEditor, event: KeyLike, refs: KeyRefs): boolean {
  const plainEnter = event.key === ENTER_KEY && !event.metaKey && !event.ctrlKey
  if (!refs.document.current || !plainEnter) return false
  const shape = shapeOf(editor)
  return shape.slashQuery === null && shape.mentionQuery === null
}

function caretEdges(editor: PlateEditor): CaretEdges {
  const { selection } = editor
  if (!selection || !RangeApi.isCollapsed(selection)) return { atStart: false, atEnd: false }
  const docStart = editor.api.start([])
  const docEnd = editor.api.end([])
  return {
    atStart: !!docStart && PointApi.equals(selection.anchor, docStart),
    atEnd: !!docEnd && PointApi.equals(selection.anchor, docEnd),
  }
}

function forwardKey(refs: KeyRefs, editor: PlateEditor, event: KeyLike) {
  const readMarkdown = () => chatValueToMarkdown(editor.children as Value)
  const forwarded = event as KeyLike as KeyboardEvent<HTMLDivElement>
  refs.handler.current(forwarded, readMarkdown, caretEdges(editor), shapeOf(editor))
}

function createKeyPlugin(refs: KeyRefs) {
  const onKeyDown = ({ editor, event }: { editor: PlateEditor; event: KeyLike }) => {
    if (selectsAll(event)) return selectEverything(editor, event)
    if (keepsNativeEnter(editor, event, refs)) return
    forwardKey(refs, editor, event)
  }
  return createPlatePlugin({ key: 'agent-chat-keys', handlers: { onKeyDown } })
}

function guardFileDrop({ event }: { event: DragEvent }) {
  if (!event.dataTransfer?.types.includes(FILES_TYPE)) return
  event.preventDefault()
  return true
}

function createDropGuardPlugin() {
  return createPlatePlugin({ key: 'agent-chat-drop-guard', handlers: { onDrop: guardFileDrop } })
}

type PasteSource = Pick<ChatMarkdownEditorProps, 'wsId' | 'chatId' | 'onAttachFiles'>

function createPastePlugin(
  source: PasteSource,
  attachRef: RefObject<PasteSource['onAttachFiles']>,
) {
  const { wsId, chatId, onAttachFiles } = source
  if (wsId && chatId) return createChatPastePlugin(chatUploadSink(wsId, chatId))
  if (!onAttachFiles) return undefined
  return createChatPastePlugin((_, files) => attachRef.current?.(files))
}

function useChatEditor(props: ChatMarkdownEditorProps, refs: KeyRefs) {
  const attachRef = useRef(props.onAttachFiles)
  attachRef.current = props.onAttachFiles
  const titlePlugin = useMemo(() => createDocumentTitlePlugin(() => refs.document.current), [refs])
  const keyPlugin = useMemo(() => createKeyPlugin(refs), [refs])
  const dropGuardPlugin = useMemo(createDropGuardPlugin, [])
  const [pastePlugin] = useState(() => createPastePlugin(props, attachRef))
  const base = [
    ...chatComposerPlugins,
    chatComposerStructurePlugin,
    titlePlugin,
    ChatComposerChipPlugin,
    keyPlugin,
    dropGuardPlugin,
  ]
  const { persistAs } = props
  return usePlateEditor({
    plugins: pastePlugin ? [...base, pastePlugin] : base,
    value: () => (persistAs && storedDraft(persistAs)) || [],
    autoSelect: 'end',
    navigationFeedback: false,
    nodeId: true,
  })
}

function useDraftKeeper(editor: PlateEditor, persistAs: string | undefined) {
  return useCallback(() => {
    const rewritten = editor.operations.some((op) => op.type !== 'set_selection')
    if (persistAs && rewritten) keepDraft(persistAs, editor.children as Value)
  }, [editor, persistAs])
}

function useLoader(
  editor: PlateEditor,
  loadedRef: RefObject<Value | null>,
  reportLoaded: () => void,
) {
  return useCallback(
    (markdown: string) => {
      loadValue(editor, chatMarkdownToValue(markdown))
      loadedRef.current = editor.children as Value
      editor.tf.focus()
      reportLoaded()
    },
    [editor, loadedRef, reportLoaded],
  )
}

function useEditorActions(editor: PlateEditor, props: ChatMarkdownEditorProps) {
  const shapeHandlerRef = useRef(props.onShapeChange)
  shapeHandlerRef.current = props.onShapeChange
  const loadedRef = useRef<Value | null>(null)
  const report = useCallback(() => shapeHandlerRef.current(shapeOf(editor), 'edit'), [editor])
  const reportLoaded = useCallback(() => shapeHandlerRef.current(shapeOf(editor), 'load'), [editor])
  const keepRewrite = useDraftKeeper(editor, props.persistAs)
  const handleChange = useCallback(() => {
    const ops = editor.operations
    if (ops.length > 0 && ops.every((op) => op.type === 'set_selection')) return
    keepRewrite()
    if (editor.children !== loadedRef.current) return report()
    reportLoaded()
  }, [editor, keepRewrite, report, reportLoaded])
  const focusAtEnd = useCallback(() => focusEnd(editor), [editor])
  const focusAndReport = useCallback(() => {
    editor.tf.focus()
    report()
  }, [editor, report])
  const load = useLoader(editor, loadedRef, reportLoaded)
  return useMemo(
    () => ({
      editor,
      loadedRef,
      report,
      reportLoaded,
      keepRewrite,
      handleChange,
      focusAtEnd,
      focusAndReport,
      load,
    }),
    [editor, report, reportLoaded, keepRewrite, handleChange, focusAtEnd, focusAndReport, load],
  )
}

type Actions = ReturnType<typeof useEditorActions>

function insertAttachment(actions: Actions, markdown: string) {
  insertAttachmentMarkdownInto(actions.editor, markdown)
  actions.focusAndReport()
}

function insertImage(actions: Actions, objectUrl: string, alt: string) {
  insertPendingImageInto(actions.editor, objectUrl, alt)
  actions.focusAndReport()
}

function settleImage(actions: Actions, objectUrl: string, finalMarkdown: string | null) {
  settlePendingImageInto(actions.editor, objectUrl, finalMarkdown)
  actions.report()
}

function appendMarkdown(actions: Actions, markdown: string) {
  const { editor } = actions
  if (shapeOf(editor).empty) return actions.load(markdown)
  const at = [editor.children.length]
  editor.tf.insertNodes(chatMarkdownToValue(markdown), { at, select: false })
  actions.report()
}

function completeMention(actions: Actions, text: string) {
  const { editor } = actions
  const typed = mentionBefore(editor)
  if (typed === null) return
  editor.tf.delete({ distance: typed.length + 1, unit: 'character', reverse: true })
  editor.tf.insertText(text)
  actions.focusAndReport()
}

function insertTrigger(actions: Actions, trigger: '@') {
  const { editor } = actions
  editor.tf.focus()
  editor.tf.insertText(/\S$/.test(textBeforeCaret(editor)) ? ` ${trigger}` : trigger)
  actions.report()
}

function ensureCommandLine(actions: Actions) {
  const { editor } = actions
  const first = editor.children[0]
  const commandFirst = first && 'type' in first && NodeApi.string(first).startsWith('/')
  if (commandFirst) return
  if (shapeOf(editor).empty) return actions.load('/')
  editor.tf.insertNodes({ type: 'p', children: [{ text: '/' }] }, { at: [0] })
}

function startCommand(actions: Actions) {
  const { editor } = actions
  ensureCommandLine(actions)
  const end = editor.api.end([0])
  if (end) editor.tf.select(end)
  editor.tf.focus()
  actions.report()
}

function completeCommand(actions: Actions, text: string) {
  const { editor } = actions
  const [start, end] = [editor.api.start([0]), editor.api.end([0])]
  if (!start || !end) return
  editor.tf.select({ anchor: start, focus: end })
  editor.tf.insertText(text)
  actions.focusAndReport()
}

function typeIn(actions: Actions, text: string) {
  actions.focusAtEnd()
  actions.editor.tf.insertText(text)
  actions.report()
}

function buildHandle(actions: Actions): ChatMarkdownEditorHandle {
  const { editor } = actions
  return {
    insertAttachmentMarkdown: (markdown) => insertAttachment(actions, markdown),
    insertPendingImage: (objectUrl, alt) => insertImage(actions, objectUrl, alt),
    settlePendingImage: (objectUrl, finalMarkdown) =>
      settleImage(actions, objectUrl, finalMarkdown),
    getMarkdown: () => chatValueToMarkdown(editor.children as Value),
    setMarkdown: actions.load,
    appendMarkdown: (markdown) => appendMarkdown(actions, markdown),
    completeMention: (text) => completeMention(actions, text),
    insertTrigger: (trigger) => insertTrigger(actions, trigger),
    startCommand: () => startCommand(actions),
    completeCommand: (text) => completeCommand(actions, text),
    typeIn: (text) => typeIn(actions, text),
    focus: actions.focusAtEnd,
    holdsFocus: () => editor.api.isFocused(),
    clear: () => actions.load(''),
  }
}

function adoptStoredDraft(actions: Actions) {
  const { editor, loadedRef, reportLoaded } = actions
  if (shapeOf(editor).empty) return
  loadedRef.current = editor.children as Value
  reportLoaded()
}

function afterBoth(first: () => void, second: () => void) {
  return () => {
    first()
    second()
  }
}

function useDraftBox(actions: Actions, persistAs: string | undefined) {
  const { editor, keepRewrite, load } = actions
  useEffect(() => {
    if (!persistAs) return
    adoptStoredDraft(actions)
    const read = () => chatValueToMarkdown(editor.children as Value)
    return afterBoth(openDraftBox(persistAs, { read, write: load }), keepRewrite)
  }, [actions, editor, keepRewrite, load, persistAs])
}

function observeHeight(node: HTMLDivElement, onHeightChange: (height: number) => void) {
  const report = () => {
    const height = layoutHeight(node)
    if (height > 0) onHeightChange(height)
  }
  report()
  const observer = new ResizeObserver(report)
  observer.observe(node)
  return observer
}

function useHeightReporter(onHeightChange: ChatMarkdownEditorProps['onHeightChange']) {
  const observerRef = useRef<ResizeObserver | null>(null)
  return useCallback(
    (node: HTMLDivElement | null) => {
      observerRef.current?.disconnect()
      observerRef.current = null
      if (!node || !onHeightChange) return
      observerRef.current = observeHeight(node, onHeightChange)
    },
    [onHeightChange],
  )
}

export function ChatMarkdownEditor(props: ChatMarkdownEditorProps) {
  const { locked = false, persistAs, ref } = props
  const documentRef = useRef(!!props.document)
  documentRef.current = !!props.document
  const handlerRef = useRef(props.onKeyDown)
  handlerRef.current = props.onKeyDown
  const refs = useMemo(() => ({ document: documentRef, handler: handlerRef }), [])
  const editor = useChatEditor(props, refs)
  const actions = useEditorActions(editor, props)
  useImperativeHandle(ref, () => {
    const handle = buildHandle(actions)
    return locked ? { ...handle, ...LOCKED_WRITES } : handle
  }, [actions, locked])
  useDraftBox(actions, persistAs)
  const reportHeightFrom = useHeightReporter(props.onHeightChange)

  return (
    <Plate editor={editor} onChange={actions.handleChange} readOnly={locked}>
      <PlateContent
        ref={reportHeightFrom}
        autoFocus={props.autoFocus && !IS_MOBILE}
        placeholder={props.placeholder}
        spellCheck={false}
        autoCorrect="off"
        aria-label={props.ariaLabel}
        aria-expanded={props.expanded}
        aria-controls={props.controls}
        className={cn('field', props.className)}
        style={props.style}
      />
    </Plate>
  )
}
