import { describe, expect, it } from 'vitest'
import {
  attachSheetFiles,
  percentOf,
  rowNote,
  summarize,
} from '@/features/agent/composer/attach/staged/attach-staged'
import type { Staged } from '@/features/agent/composer/attach/staged/staged'

const item = (patch: Partial<Staged>): Staged => ({
  id: 1,
  name: 'a.png',
  bytes: 2048,
  status: 'done',
  ...patch,
})

describe('rowNote', () => {
  it.each<[string, Partial<Staged>, string]>([
    ['a finished file', {}, '2.00 KB · Uploaded'],
    ['a tiny file', { bytes: 10 }, '10 bytes · Uploaded'],
    ['a megabyte file', { bytes: 3 * 1024 * 1024 }, '3.00 MB · Uploaded'],
    ['a fractional megabyte file', { bytes: 1.5 * 1024 * 1024 }, '1.50 MB · Uploaded'],
    ['an unsized file', { bytes: null }, 'Uploaded'],
    ['an upload without progress', { status: 'uploading' }, '2.00 KB · Uploading…'],
    [
      'an upload with progress',
      { status: 'uploading', loaded: 1024 },
      '1.00 KB of 2.00 KB · Uploading…',
    ],
    ['a failed file', { status: 'bad', problem: 'too large' }, '2.00 KB · too large'],
    ['a failed file with no reason', { status: 'bad' }, '2.00 KB'],
  ])('words %s', (_, patch, note) => {
    expect(rowNote(item(patch))).toBe(note)
  })
})

describe('percentOf', () => {
  it.each<[string, Partial<Staged>, number | null]>([
    ['no progress yet', {}, null],
    ['an unsized file', { bytes: null, loaded: 5 }, null],
    ['a third of a file', { bytes: 300, loaded: 100 }, 33],
    ['all of a file', { bytes: 300, loaded: 300 }, 100],
  ])('is the share for %s', (_, patch, percent) => {
    expect(percentOf(item(patch))).toBe(percent)
  })
})

describe('summarize', () => {
  it.each<[string, Staged[], object]>([
    ['nothing staged', [], { ready: false, attachLabel: 'Attach files', hint: null }],
    ['one finished file', [item({})], { ready: true, attachLabel: 'Attach 1 file', hint: null }],
    [
      'two files, one still uploading',
      [item({}), item({ id: 2, status: 'uploading' })],
      { ready: false, attachLabel: 'Attach 2 files', hint: 'Uploading 1 of 2…' },
    ],
    [
      'a finished file beside a failed one',
      [item({}), item({ id: 2, status: 'bad' })],
      { ready: true, attachLabel: 'Attach 1 file', hint: null },
    ],
    [
      'only a failed file',
      [item({ status: 'bad' })],
      { ready: false, attachLabel: 'Attach files', hint: null },
    ],
  ])('summarises %s', (_, items, expected) => {
    expect(summarize(items)).toEqual(expected)
  })
})

describe('attachSheetFiles', () => {
  it('describes each staged file for the native sheet', () => {
    const retry = () => {}
    const files = attachSheetFiles([
      item({ status: 'uploading', loaded: 1024 }),
      item({ id: 2, name: 'b.pdf', status: 'bad', problem: 'x', retry }),
    ])

    expect(files).toEqual([
      {
        id: '1',
        name: 'a.png',
        detail: '1.00 KB of 2.00 KB · Uploading…',
        status: 'uploading',
        percent: 50,
        canRetry: false,
      },
      {
        id: '2',
        name: 'b.pdf',
        detail: '2.00 KB · x',
        status: 'bad',
        percent: null,
        canRetry: true,
      },
    ])
  })
})
