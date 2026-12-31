import { Readable } from 'node:stream'
import { tool } from '../simulator/tool.mjs'

const PATIENCE_MS = 30_000
const WITH_THE_LINE = `exec 3<&0
"$@" 3<&- &
work=$!
{ cat <&3; kill -TERM $work; } >/dev/null 2>&1 &
wait $work`

export const endsWithTheLine = (...words) => ['sh', '-c', WITH_THE_LINE, 'sh', ...words]

const openLine = () => new Readable({ read() {} })

export async function makeEar(inside, path) {
  const [command, ...args] = inside(['mkfifo', path])
  await tool(command, args)
}

export async function hear(inside, path, patience = PATIENCE_MS) {
  const [command, ...args] = inside(endsWithTheLine('cat', path))
  const limit = AbortSignal.timeout(patience)
  try {
    return await tool(command, args, { give: openLine(), signal: limit })
  } catch (error) {
    if (!limit.aborted) throw error
    throw new Error(`nothing was written to ${path} for ${patience / 1000} seconds`)
  }
}
