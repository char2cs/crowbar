import { describe, expect, it } from 'vitest'
import {
  registerWebview,
  unregisterWebview,
  webviewCreated,
} from '@/features/browser/lib/webview-registry'

describe('webview registry', () => {
  it('hands back the creation promise of a registered webview', () => {
    const created = Promise.resolve()
    registerWebview('reg-a', created)
    expect(webviewCreated('reg-a')).toBe(created)
    expect(webviewCreated('reg-unknown')).toBeUndefined()
  })

  it('unregistering returns the promise once and forgets it', () => {
    const created = Promise.resolve()
    registerWebview('reg-b', created)
    expect(unregisterWebview('reg-b')).toBe(created)
    expect(webviewCreated('reg-b')).toBeUndefined()
    expect(unregisterWebview('reg-b')).toBeUndefined()
  })
})
