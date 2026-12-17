import { describe, expect, it } from 'vitest'
import { useWebviewRegistryStore } from '@/features/browser/stores/webview-registry-store'

describe('webview registry', () => {
  it.each([
    {
      name: 'hands back the creation promise of a registered webview',
      id: 'reg-a',
      register: true,
      unregister: false,
    },
    {
      name: 'knows nothing about an unregistered webview',
      id: 'reg-unknown',
      register: false,
      unregister: false,
    },
    {
      name: 'unregistering returns the promise once and forgets it',
      id: 'reg-b',
      register: true,
      unregister: true,
    },
  ])('$name', ({ id, register, unregister }) => {
    const created = Promise.resolve()
    if (register) useWebviewRegistryStore.getState().register(id, created)
    const expected = register ? created : undefined
    if (unregister) {
      expect(useWebviewRegistryStore.getState().unregister(id)).toBe(expected)
      expect(useWebviewRegistryStore.getState().get(id)).toBeUndefined()
      expect(useWebviewRegistryStore.getState().unregister(id)).toBeUndefined()
      return
    }
    expect(useWebviewRegistryStore.getState().get(id)).toBe(expected)
  })
})
