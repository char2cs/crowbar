import { describe, expect, it } from 'vitest'
import { madeWorkers } from '@/__tests__/__mocks__/monaco-workers/made-workers'
import '@/features/editor/monaco/monaco-environment'

describe('MonacoEnvironment', () => {
  it.each([
    ['json', 'json'],
    ['css', 'css'],
    ['scss', 'css'],
    ['less', 'css'],
    ['html', 'html'],
    ['handlebars', 'html'],
    ['razor', 'html'],
    ['typescript', 'editor'],
    ['', 'editor'],
  ])('label %j starts the %s worker', (label, worker) => {
    madeWorkers.length = 0
    window.MonacoEnvironment?.getWorker('id', label)
    expect(madeWorkers).toEqual([worker])
  })
})
