import { afterEach, describe, expect, it, vi } from 'vitest'
import { fileNameOf, readDesktopFile } from '@/lib/shell/desktop-file-upload'
import { UserFacingError } from '@/lib/errors/user-facing-error'

const shell = vi.hoisted(() => ({ config: null as null | { api: string } }))

vi.mock('@/sdk/shell/shell-config', () => ({ shellConfig: () => shell.config }))

const LIMIT = { bytes: 10, label: '10 B' }

function respond(body: string, init?: ResponseInit): Response {
  return new Response(body, init)
}

afterEach(() => {
  vi.unstubAllGlobals()
  shell.config = null
})

describe('fileNameOf', () => {
  it.each([
    { path: '/a/b/c.png', expected: 'c.png' },
    { path: 'C:\\a\\b.txt', expected: 'b.txt' },
    { path: '/a/b/', expected: 'file' },
  ])('$path', ({ path, expected }) => {
    expect(fileNameOf(path)).toBe(expected)
  })
})

type Row = {
  name: string
  config: null | { api: string }
  fetches: Response[]
}

function arrange({ config, fetches }: Row) {
  shell.config = config
  const queue = [...fetches]
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => queue.shift()),
  )
}

describe('readDesktopFile', () => {
  it.each<Row>([
    {
      name: 'reads a dropped file through the shell api',
      config: { api: 'crowbar://x' },
      fetches: [respond('hello', { headers: { 'content-type': 'text/plain' } })],
    },
  ])('$name', async (row) => {
    arrange(row)
    const file = await readDesktopFile({ path: '/tmp/a.txt', name: 'a.txt' }, LIMIT)
    expect({ name: file.name }).toEqual({ name: 'a.txt' })
  })

  it.each<Row & { message: string }>([
    {
      name: 'rejects a dropped file the shell calls too large',
      config: { api: 'crowbar://x' },
      fetches: [respond('', { status: 413 })],
      message: 'a.txt is larger than the 10 B limit',
    },
    {
      name: 'rejects a body that turns out larger than the limit',
      config: { api: 'crowbar://x' },
      fetches: [respond('x'.repeat(11))],
      message: 'a.txt is larger than the 10 B limit',
    },
    {
      name: 'reports an unreadable file when the response is not ok',
      config: { api: 'crowbar://x' },
      fetches: [respond('', { status: 500 })],
      message: 'could not read a.txt to send it to the remote host',
    },
    {
      name: 'reports an unreadable file when the page is not hosted by the shell',
      config: null,
      fetches: [],
      message: 'could not read a.txt to send it to the remote host',
    },
  ])('$name', async ({ message, ...row }) => {
    arrange(row)
    await expect(readDesktopFile({ path: '/tmp/a.txt', name: 'a.txt' }, LIMIT)).rejects.toThrow(
      new UserFacingError(message),
    )
  })
})
