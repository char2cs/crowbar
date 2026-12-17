import { describe, expect, it, vi } from 'vitest'

const workers = vi.hoisted(() => ({ made: [] as string[] }))

vi.mock('monaco-editor/esm/vs/editor/editor.worker?worker', () => ({
  default: class {
    constructor() {
      workers.made.push('editor')
    }
  },
}))
vi.mock('monaco-editor/esm/vs/language/css/css.worker?worker', () => ({
  default: class {
    constructor() {
      workers.made.push('css')
    }
  },
}))
vi.mock('monaco-editor/esm/vs/language/html/html.worker?worker', () => ({
  default: class {
    constructor() {
      workers.made.push('html')
    }
  },
}))
vi.mock('monaco-editor/esm/vs/language/json/json.worker?worker', () => ({
  default: class {
    constructor() {
      workers.made.push('json')
    }
  },
}))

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
    workers.made.length = 0
    window.MonacoEnvironment?.getWorker('id', label)
    expect(workers.made).toEqual([worker])
  })
})
