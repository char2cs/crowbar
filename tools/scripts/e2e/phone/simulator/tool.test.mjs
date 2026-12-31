import { expect, test } from 'bun:test'
import { tool } from './tool.mjs'

test('a tool that hangs is ended and named', async () => {
  const signal = AbortSignal.timeout(20)
  await expect(tool('sleep', ['30'], { signal })).rejects.toThrow('sleep 30 did not end in time')
})

test.each([
  [['-c', 'echo heard'], 'heard\n', null],
  [['-c', 'echo why >&2; exit 3'], null, /ended with 3:\n.*why/s],
])('sh %p', async (args, said, complaint) => {
  const answer = await tool('sh', args).catch((error) => error.message)
  complaint ? expect(answer).toMatch(complaint) : expect(answer).toBe(said)
})
