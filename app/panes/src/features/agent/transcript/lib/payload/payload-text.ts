const ESC_CODE = 27
const BEL_CODE = 7
const ESC = String.fromCharCode(ESC_CODE)
const BEL = String.fromCharCode(BEL_CODE)
const ANSI = new RegExp(
  `${ESC}(?:\\[[0-?]*[ -/]*[@-~]|\\][^${BEL}${ESC}]*(?:${BEL}|${ESC}\\\\)|[@-Z\\\\-_])`,
  'g',
)
const isText = (value: unknown): value is string => typeof value === 'string'

export const plain = (text: string) => text.replace(ANSI, '')
const isFilled = (value: unknown): value is object =>
  value !== null && typeof value === 'object' && Object.keys(value).length > 0

const multiline = (head: string, value: string, pad: string): string[] => [
  `${pad}${head} |`,
  ...plain(value)
    .replace(/\n$/, '')
    .split('\n')
    .map((l) => `${pad}  ${l}`),
]

function scalarText(value: unknown): string {
  if (!isText(value)) return JSON.stringify(value)
  return value === '' ? '""' : plain(value)
}

function entry(head: string, value: unknown, pad: string): string[] {
  if (isText(value) && value.includes('\n')) return multiline(head, value, pad)
  if (isFilled(value)) return [`${pad}${head}`, ...block(value, `${pad}  `)]
  return [`${pad}${head} ${scalarText(value)}`]
}

const block = (value: object, pad: string): string[] =>
  Array.isArray(value)
    ? value.flatMap((item) => entry('-', item, pad))
    : Object.entries(value).flatMap(([key, item]) => entry(`${key}:`, item, pad))

export function payloadText(text: string): string {
  try {
    const value: unknown = JSON.parse(text)
    if (isFilled(value)) return block(value, '').join('\n')
    return isText(value) ? plain(value) : text
  } catch {
    return plain(text)
  }
}
