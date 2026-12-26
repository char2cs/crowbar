import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { sayHello } from '@/features/hosts/lib/probe/host-hello'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const envelope = (status: number, body: object) => new Response(JSON.stringify(body), { status })
const greeting = (minimum: number) =>
  envelope(200, { success: true, data: { 'min-client-revision': minimum } })
const hello = () => sayHello('h1', new AbortController().signal)

let fetchMock: ReturnType<typeof vi.fn>

beforeEach(() => {
  ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = {}
  pairRemoteHost('h1')
  fetchMock = vi.fn()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
  resetHostWorld()
  delete (window as unknown as Record<string, unknown>).__TAURI_INTERNALS__
})

describe('sayHello', () => {
  it.each([
    ['a good hello', () => greeting(1), 'up'],
    [
      'a route that is not there',
      () => new Response('404 page', { status: 404 }),
      'update-required',
    ],
    ['a fallback page', () => new Response('<!doctype html>', { status: 200 }), 'update-required'],
    ['an upgrade refusal', () => envelope(426, { success: false, error: 'U' }), 'update-required'],
    ['a host that needs a newer client', () => greeting(2), 'update-required'],
    [
      'JSON of another shape',
      () => envelope(200, { success: true, data: { ok: 1 } }),
      'update-required',
    ],
  ])('answers %s', async (_name, answer, status) => {
    fetchMock.mockImplementation(async () => answer())

    expect(await hello()).toBe(status)
  })

  it.each([
    ['the Engine’s own not-found', 404],
    ['a server error', 500],
  ])('fails on %s rather than asking for an update', async (_name, code) => {
    fetchMock.mockImplementation(async () => envelope(code, { success: false, error: 'no' }))

    await expect(hello()).rejects.toThrow()
  })
})
