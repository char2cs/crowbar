import { afterEach, beforeEach, describe, expect, test } from 'bun:test'
import { once } from 'node:events'
import { connect, createServer } from 'node:net'
import { Detour } from './detour.mjs'

let detour
let heard
let computer

const say = async (port, text) => {
  const phone = connect(port, '127.0.0.1')
  await once(phone, 'connect')
  phone.write(text)
  const [answer] = await once(phone, 'data')
  phone.destroy()
  return answer.toString()
}

beforeEach(async () => {
  heard = []
  computer = createServer((phone) => {
    phone.on('error', () => {})
    phone.on('data', (bytes) => {
      heard.push(bytes.toString())
      phone.write(`heard ${bytes}`)
    })
  })
  computer.listen(0, '127.0.0.1')
  await once(computer, 'listening')
  detour = new Detour(computer.address().port)
  await detour.open()
})

afterEach(async () => {
  await detour.cut()
  computer.close()
})

describe('the way between phone and computer', () => {
  test('passes every byte both ways', async () => {
    expect(await say(detour.port, 'hello')).toBe('heard hello')
  })

  test('holds bytes back and gives them all when it lets go', async () => {
    const phone = connect(detour.port, '127.0.0.1')
    await once(phone, 'connect')
    phone.write('one')
    await once(phone, 'data')
    detour.hold()
    phone.write('two')
    expect(await say(computer.address().port, 'direct')).toBe('heard direct')
    expect(heard).toEqual(['one', 'direct'])
    const answered = once(phone, 'data')
    detour.letGo()
    expect((await answered)[0].toString()).toBe('heard two')
    phone.destroy()
  })

  test('takes the connections and still takes new ones', async () => {
    const phone = connect(detour.port, '127.0.0.1')
    phone.write('one')
    await once(phone, 'data')
    const closed = once(phone, 'close')
    detour.dropConnections()
    await closed
    expect(await say(detour.port, 'again')).toBe('heard again')
  })

  test.each([['the same port', false], ['another port', true]])(
    'is gone while it is cut and comes back on %s',
    async (_, moves) => {
      const before = detour.port
      await detour.cut()
      await expect(say(before, 'hello')).rejects.toThrow()
      await detour.comeBack(moves ? 0 : before)
      expect(detour.port === before).toBe(!moves)
      expect(await say(detour.port, 'back')).toBe('heard back')
    },
  )
})
