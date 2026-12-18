'use client'

import * as React from 'react'

import type { Point, TElement } from 'platejs'

import { ComboboxProvider, useComboboxStore } from '@ariakit/react'
import { useComboboxInput, useHTMLInputCursorState } from '@platejs/combobox/react'
import { useEditorRef } from 'platejs/react'

import { InlineComboboxContext } from './inline-combobox-context'
import type { InlineComboboxContextValue } from './inline-combobox-context-value'
import { type InlineComboboxFilter, defaultInlineComboboxFilter } from './inline-combobox-filter'
import { useInsertPointRef } from './use-insert-point-ref'

type InlineComboboxProps = {
  children: React.ReactNode
  element: TElement
  trigger: string
  filter?: InlineComboboxFilter | false
  hideWhenNoValue?: boolean
  showTrigger?: boolean
  value?: string
  setValue?: Dispatch<string>
}

type Dispatch<T> = React.Dispatch<T>

type CancelCause = Parameters<
  NonNullable<Parameters<typeof useComboboxInput>[0]['onCancelInput']>
>[0]

function useControlledValue({ setValue: setValueProp, value: valueProp }: InlineComboboxProps) {
  const [valueState, setValueState] = React.useState('')
  const hasValueProp = valueProp !== undefined
  const value = hasValueProp ? valueProp : valueState

  const setValue = React.useCallback(
    (newValue: string) => {
      setValueProp?.(newValue)
      if (!hasValueProp) setValueState(newValue)
    },
    [setValueProp, hasValueProp],
  )

  return { setValue, value }
}

type CancelInput = {
  at?: Point
  cause: CancelCause
  editor: ReturnType<typeof useEditorRef>
  text: string
}

function cancelInput({ at, cause, editor, text }: CancelInput) {
  if (cause !== 'backspace') editor.tf.insertText(text, { at })
  if (cause === 'arrowLeft' || cause === 'arrowRight') {
    editor.tf.move({ distance: 1, reverse: cause === 'arrowLeft' })
  }
}

function useInlineComboboxInput(props: InlineComboboxProps, value: string) {
  const editor = useEditorRef()
  const inputRef = React.useRef<HTMLInputElement>(null)
  const cursorState = useHTMLInputCursorState(inputRef)
  const insertPointRef = useInsertPointRef(props.element)

  const onCancelInput = (cause: CancelCause) =>
    cancelInput({
      at: insertPointRef.current?.current ?? undefined,
      cause,
      editor,
      text: props.trigger + value,
    })

  const input = useComboboxInput({
    cancelInputOnBlur: true,
    cursorState,
    autoFocus: true,
    ref: inputRef,
    onCancelInput,
  })

  return { inputProps: input.props, inputRef, removeInput: input.removeInput }
}

function activateFirstItem(store: ReturnType<typeof useComboboxStore>) {
  if (!store.getState().activeId) store.setActiveId(store.first())
}

function useFirstItemActive(store: ReturnType<typeof useComboboxStore>) {
  const items = store.useState('items')

  React.useEffect(() => {
    activateFirstItem(store)
  }, [items, store])

  return items
}

export function InlineCombobox(props: InlineComboboxProps) {
  const { children, filter = defaultInlineComboboxFilter, hideWhenNoValue = false } = props
  const { showTrigger = true, trigger } = props
  const { setValue, value } = useControlledValue(props)
  const { inputProps, inputRef, removeInput } = useInlineComboboxInput(props, value)
  const [hasEmpty, setHasEmpty] = React.useState(false)

  const contextValue: InlineComboboxContextValue = React.useMemo(
    () => ({ filter, inputProps, inputRef, removeInput, setHasEmpty, showTrigger, trigger }),
    [trigger, showTrigger, filter, inputRef, inputProps, removeInput, setHasEmpty],
  )

  const store = useComboboxStore({
    setValue: (newValue) => React.startTransition(() => setValue(newValue)),
  })
  const items = useFirstItemActive(store)
  const isOpen = (items.length > 0 || hasEmpty) && (!hideWhenNoValue || value.length > 0)

  return (
    <span contentEditable={false}>
      <ComboboxProvider open={isOpen} store={store}>
        <InlineComboboxContext.Provider value={contextValue}>
          {children}
        </InlineComboboxContext.Provider>
      </ComboboxProvider>
    </span>
  )
}
