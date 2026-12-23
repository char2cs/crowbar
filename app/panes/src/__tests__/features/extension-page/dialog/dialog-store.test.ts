import { beforeEach, describe, expect, it } from 'vitest'
import type { DialogRequest } from '@/features/extension-page/dialog/dialog-request'
import { useExtensionDialogStore } from '@/features/extension-page/dialog/dialog-store'

const request = (id: string) => ({ id }) as DialogRequest
const store = () => useExtensionDialogStore.getState()

beforeEach(() => useExtensionDialogStore.setState({ dialog: null }))

describe('useExtensionDialogStore', () => {
  it('holds one dialog at a time and says whether it opened', () => {
    expect(store().open(request('a'))).toBe(true)
    expect(store().open(request('b'))).toBe(false)
    expect(store().dialog?.id).toBe('a')
  })

  it('gives its dialog up once, and only to its own id', () => {
    store().open(request('a'))

    expect(store().take('b')).toBeNull()
    expect(store().take('a')?.id).toBe('a')
    expect(store().take('a')).toBeNull()
  })
})
