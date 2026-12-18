import { describe, expect, it } from 'vitest'
import { daemonChanges, noteDaemonChange } from '@/lib/transport/daemon-changes'

describe('daemon changes', () => {
  it.each([
    { name: 'counts one note', notes: 1 },
    { name: 'counts several notes', notes: 3 },
  ])('$name', ({ notes }) => {
    const before = daemonChanges()
    Array.from({ length: notes }).forEach(noteDaemonChange)
    expect(daemonChanges() - before).toBe(notes)
  })
})
