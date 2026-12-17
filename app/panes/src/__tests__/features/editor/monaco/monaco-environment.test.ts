import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/features/editor/monaco/monaco-environment'

class RecordingWorker {
  constructor(readonly scriptUrl: string | URL) {}
}

function workerFor(label: string): RecordingWorker {
  return window.MonacoEnvironment?.getWorker('id', label) as unknown as RecordingWorker
}

describe('MonacoEnvironment', () => {
  beforeEach(() => {
    vi.stubGlobal('Worker', RecordingWorker)
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it.each([
    ['scss', 'css'],
    ['less', 'css'],
    ['handlebars', 'html'],
    ['razor', 'html'],
    ['json', 'json'],
    ['typescript', 'editor'],
  ])('routes the %s label to the %s worker', (label, worker) => {
    expect(String(workerFor(label).scriptUrl)).toContain(worker)
  })

  it('shares one worker script across labels of the same language', () => {
    expect(String(workerFor('css').scriptUrl)).toBe(String(workerFor('less').scriptUrl))
  })
})
