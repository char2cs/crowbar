import { spawn } from 'node:child_process'
import { Readable } from 'node:stream'

export async function tool(
  command,
  args,
  { cwd, env, signal, give = Readable.from([]), take = 'utf8' } = {},
) {
  const child = spawn(command, args, { cwd, signal, env: { ...process.env, ...env } })
  child.stdin.on('error', () => {})
  const told = `${command} ${args.join(' ')}`
  give.pipe(child.stdin)
  const [said, complained, code] = await Promise.all([
    collect(child.stdout),
    collect(child.stderr),
    ended(child).catch((error) => {
      throw signal?.aborted ? new Error(`${told} did not end in time`) : error
    }),
  ])
  if (code !== 0) throw new Error(`${told} ended with ${code}:\n${tail(said, complained)}`)
  return take === 'bytes' ? said : said.toString('utf8')
}

export function ended(child) {
  return new Promise((resolve, reject) => {
    child.once('error', reject)
    child.once('close', (code, signal) => resolve(code ?? signal))
  })
}

async function collect(stream) {
  const parts = []
  for await (const part of stream) parts.push(part)
  return Buffer.concat(parts)
}

function tail(...outputs) {
  const lines = outputs.flatMap((output) => output.toString('utf8').trim().split('\n'))
  return lines.slice(-30).join('\n')
}
