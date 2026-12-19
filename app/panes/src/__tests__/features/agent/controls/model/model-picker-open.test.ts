import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  openModelPicker,
  useModelPickerOpen,
} from '@/features/agent/controls/model/model-picker-open'

describe('useModelPickerOpen', () => {
  it('keeps its own open state for a picker with no chat', () => {
    const { result } = renderHook(() => useModelPickerOpen(undefined))
    expect(result.current[0]).toBe(false)
    act(() => result.current[1](true))
    expect(result.current[0]).toBe(true)
  })

  it('opens from outside for the chat it belongs to', () => {
    const { result } = renderHook(() => useModelPickerOpen('c1'))
    act(() => openModelPicker('c1'))
    expect(result.current[0]).toBe(true)
    act(() => result.current[1](false))
    expect(result.current[0]).toBe(false)
  })

  it.each(['c1', 'c2'])('opens only the picker of chat %s', (chatId) => {
    const first = renderHook(() => useModelPickerOpen('c1'))
    const second = renderHook(() => useModelPickerOpen('c2'))
    act(() => openModelPicker(chatId))
    expect([first.result.current[0], second.result.current[0]]).toEqual([
      chatId === 'c1',
      chatId === 'c2',
    ])
    act(() => first.result.current[1](false))
    act(() => second.result.current[1](false))
  })

  it('does not close a chat’s picker that another chat’s picker was asked to close', () => {
    const first = renderHook(() => useModelPickerOpen('c1'))
    const second = renderHook(() => useModelPickerOpen('c2'))
    act(() => openModelPicker('c1'))
    act(() => second.result.current[1](false))
    expect(first.result.current[0]).toBe(true)
    act(() => first.result.current[1](false))
  })
})
