import type { SerializeMdOptions } from '@platejs/markdown'

const LONGEST_PARAGRAPH = 128 * 1024
const LAST_LINE_ENDING = -3
const PARAGRAPH = 'paragraph'
const DATA = 'data'

type RemarkPlugin = NonNullable<SerializeMdOptions['remarkPlugins']>[number]
type Code = number | null
type Reading = (code: Code) => Reading | undefined

interface Effects {
  enter: (type: string) => unknown
  exit: (type: string) => unknown
  consume: (code: Code) => void
}

interface Reader {
  now: () => { offset: number }
}

interface Extension {
  contentInitial: {
    null: { partial: true; tokenize: typeof readPlain }
  }
}

const isLineEnding = (code: number) => code <= LAST_LINE_ENDING

function readPlain(this: Reader, effects: Effects, ok: Reading, nok: Reading): Reading {
  const from = this.now().offset
  const atEnd = (code: Code) => {
    if (this.now().offset - from <= LONGEST_PARAGRAPH) return nok(code)
    effects.exit(DATA)
    effects.exit(PARAGRAPH)
    return ok(code)
  }
  const read: Reading = (code) => {
    if (code === null) return atEnd(code)
    effects.consume(code)
    if (!isLineEnding(code)) return read
    effects.exit(DATA)
    effects.enter(DATA)
    return read
  }
  return (code) => {
    effects.enter(PARAGRAPH)
    effects.enter(DATA)
    return read(code)
  }
}

export function remarkLongParagraph(this: ThisParameterType<RemarkPlugin>) {
  const data = this.data() as { micromarkExtensions?: Extension[] }
  const plain: Extension = { contentInitial: { null: { partial: true, tokenize: readPlain } } }
  data.micromarkExtensions = [...(data.micromarkExtensions ?? []), plain]
}
