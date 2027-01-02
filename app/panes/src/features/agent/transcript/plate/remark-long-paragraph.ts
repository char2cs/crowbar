import type { SerializeMdOptions } from '@platejs/markdown'

export const LONGEST_PARAGRAPH = 16 * 1024
const LAST_LINE_ENDING = -3
const HEADING_MARK = 35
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

type Tokenize = (this: Reader, effects: Effects, ok: Reading, nok: Reading) => Reading

interface Construct {
  partial: true
  tokenize: Tokenize
}

interface Extension {
  contentInitial: { null: Construct }
  flow: { [HEADING_MARK]: Construct }
}

const isLineEnding = (code: Code) => code !== null && code <= LAST_LINE_ENDING
const isTextEnd = (code: Code) => code === null
const isLineOver = (code: Code) => isTextEnd(code) || isLineEnding(code)

interface Ways {
  isOver: (code: Code) => boolean
  end: Reading
}

function readingOf(effects: Effects, { isOver, end }: Ways): Reading {
  const read: Reading = (code) => {
    if (isOver(code)) return end(code)
    effects.consume(code)
    if (!isLineEnding(code)) return read
    effects.exit(DATA)
    effects.enter(DATA)
    return read
  }
  return read
}

const closing =
  (effects: Effects, ok: Reading): Reading =>
  (code) => {
    effects.exit(DATA)
    effects.exit(PARAGRAPH)
    return ok(code)
  }

const opening =
  (effects: Effects, read: Reading): Reading =>
  (code) => {
    effects.enter(PARAGRAPH)
    effects.enter(DATA)
    return read(code)
  }

function plainUntil(isOver: (code: Code) => boolean): Construct {
  const tokenize: Tokenize = function (effects, ok, nok) {
    const from = this.now().offset
    const close = closing(effects, ok)
    const end: Reading = (code) =>
      this.now().offset - from > LONGEST_PARAGRAPH ? close(code) : nok(code)
    return opening(effects, readingOf(effects, { isOver, end }))
  }
  return { partial: true, tokenize }
}

const PLAIN: Extension = {
  contentInitial: { null: plainUntil(isTextEnd) },
  flow: { [HEADING_MARK]: plainUntil(isLineOver) },
}

export function remarkLongParagraph(this: ThisParameterType<RemarkPlugin>) {
  const data = this.data() as { micromarkExtensions?: Extension[] }
  data.micromarkExtensions = [...(data.micromarkExtensions ?? []), PLAIN]
}
