import { describe, expect, it } from 'vitest'
import { formatAttachmentSize } from '@/features/agent/composer/plate/attachments/attachment-size'

describe('formatAttachmentSize', () => {
  it.each([
    [null, null],
    [-1, null],
    [Number.NaN, null],
    [0, '0 bytes'],
    [1023, '1023 bytes'],
    [1024, '1.00 KB'],
    [10 * 1024, '10.0 KB'],
    [1024 * 1024, '1.00 MB'],
    [5 * 1024 ** 3, '5.00 GB'],
    [2048 * 1024 ** 4, '2048.0 TB'],
  ])('formats %s as %s', (bytes, label) => {
    expect(formatAttachmentSize(bytes)).toBe(label)
  })
})
