import { afterEach, describe, expect, it, vi } from 'vitest'
import { encodeMultipart, fileNameOf, readDesktopFile } from '@/lib/bridge/desktop-file-upload'
import { UserFacingError } from '@/lib/errors/user-facing-error'

const runtime = vi.hoisted(() => ({ tauri: false }))
const shell = vi.hoisted(() => ({ config: null as null | { api: string } }))

vi.mock('@/lib/native/tauri-runtime', () => ({
  isTauri: () => runtime.tauri,
  convertFileSrc: (path: string) => `asset://${path}`,
}))
vi.mock('@/sdk/shell/shell-config', () => ({ shellConfig: () => shell.config }))

const LIMIT = { bytes: 10, label: '10 B' }

function respond(body: string, init?: ResponseInit): Response {
  return new Response(body, init)
}

afterEach(() => {
  vi.unstubAllGlobals()
  runtime.tauri = false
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
  tauri: boolean
  config: null | { api: string }
  fetches: Response[]
}

function arrange({ tauri, config, fetches }: Row) {
  runtime.tauri = tauri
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
      tauri: false,
      config: { api: 'crowbar://x' },
      fetches: [respond('hello', { headers: { 'content-type': 'text/plain' } })],
    },
    {
      name: 'reads an asset file in the tauri runtime',
      tauri: true,
      config: null,
      fetches: [respond('', { headers: { 'content-length': '5' } }), respond('hello')],
    },
  ])('$name', async (row) => {
    arrange(row)
    const file = await readDesktopFile('/tmp/a.txt', LIMIT)
    expect({ name: file.name }).toEqual({ name: 'a.txt' })
  })

  it.each<Row & { message: string }>([
    {
      name: 'rejects a dropped file the shell calls too large',
      tauri: false,
      config: { api: 'crowbar://x' },
      fetches: [respond('', { status: 413 })],
      message: 'a.txt is larger than the 10 B limit',
    },
    {
      name: 'rejects an asset whose declared size exceeds the limit',
      tauri: true,
      config: null,
      fetches: [respond('', { headers: { 'content-length': '99' } })],
      message: 'a.txt is larger than the 10 B limit',
    },
    {
      name: 'rejects a body that turns out larger than the limit',
      tauri: false,
      config: { api: 'crowbar://x' },
      fetches: [respond('x'.repeat(11))],
      message: 'a.txt is larger than the 10 B limit',
    },
    {
      name: 'reports an unreadable file when the response is not ok',
      tauri: false,
      config: { api: 'crowbar://x' },
      fetches: [respond('', { status: 500 })],
      message: 'could not read a.txt to send it to the remote host',
    },
    {
      name: 'reports an unreadable file when the page is not hosted by the shell',
      tauri: false,
      config: null,
      fetches: [],
      message: 'could not read a.txt to send it to the remote host',
    },
  ])('$name', async ({ message, ...row }) => {
    arrange(row)
    await expect(readDesktopFile('/tmp/a.txt', LIMIT)).rejects.toThrow(new UserFacingError(message))
  })
})

describe('encodeMultipart', () => {
  it.each([
    {
      name: 'frames fields and the file between one boundary',
      fields: { kind: 'icon' } as Record<string, string>,
      file: new File(['abc'], 'a.png', { type: 'image/png' }),
      contains: [
        'name="kind"\r\n\r\nicon\r\n',
        'name="file"; filename="a.png"',
        'Content-Type: image/png\r\n\r\nabc\r\n',
      ],
    },
    {
      name: 'defaults the content type and strips quotes and newlines from the filename',
      fields: {} as Record<string, string>,
      file: new File(['z'], 'we"ird\nname'),
      contains: ['filename="we\\"irdname"', 'Content-Type: application/octet-stream'],
    },
  ])('$name', async ({ fields, file, contains }) => {
    const { body, contentType } = await encodeMultipart(fields, 'file', file)
    const text = new TextDecoder().decode(body)
    const boundary = contentType.replace('multipart/form-data; boundary=', '')
    expect(text.endsWith(`\r\n--${boundary}--\r\n`)).toBe(true)
    contains.forEach((part) => expect(text).toContain(part))
  })
})
