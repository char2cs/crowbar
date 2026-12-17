import { describe, expect, it } from 'vitest'
import { webviewRegistry } from '@/features/browser/lib/webview-registry'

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
    if (register) webviewRegistry.register(id, created)
    const expected = register ? created : undefined
    if (unregister) {
      expect(webviewRegistry.unregister(id)).toBe(expected)
      expect(webviewRegistry.get(id)).toBeUndefined()
      expect(webviewRegistry.unregister(id)).toBeUndefined()
      return
    }
    expect(webviewRegistry.get(id)).toBe(expected)
  })
})
