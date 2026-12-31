import { expect, test } from 'bun:test'
import { Agent } from './agent.mjs'
import { Signal } from './signal.mjs'

const THREAD = { id: 't1', spaceId: 's1' }

class Stream extends Signal {
  async follow() {}
}

function agentThatReads(...texts) {
  const news = new Stream()
  const told = []
  const daemon = {
    get: async () => ({ liveRunnerId: 'r1' }),
    call: async (_, path, _payload, { 'x-crowbar-runner-token': token }) => {
      told.push([path.split('/').at(-1), token])
      return { status: 200, json: {} }
    },
  }
  const read = async () => {
    queueMicrotask(() => news.ring())
    const text = texts.shift()
    if (text === undefined) throw new Error('no such file')
    return text
  }
  return { agent: new Agent({ daemon, home: '/h', news, machine: { read } }), told }
}

test.each([
  ['is written', ['key']],
  ['is still empty', ['', 'key']],
  ['is not there yet', [undefined, '', 'key']],
])('a runner whose key %s is spoken for with its key', async (_, texts) => {
  const { agent, told } = agentThatReads(...texts)
  await agent.pickUp(THREAD, 'Mend it')
  expect(told).toEqual([
    ['session_start', 'key'],
    ['user_prompt', 'key'],
  ])
})
