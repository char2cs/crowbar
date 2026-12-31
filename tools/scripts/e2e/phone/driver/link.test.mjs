import { afterEach, describe, expect, test } from 'bun:test'
import { connect } from 'node:net'
import { DriverLink } from './link.mjs'

const QUICK = { settles: 'still', patience: 1 }
let link

async function driverThat(answers) {
  link = new DriverLink()
  const port = await link.listen()
  const driver = connect(port, '127.0.0.1')
  driver.setEncoding('utf8')
  driver.on('data', (text) => {
    for (const line of text.trim().split('\n')) answers(driver, JSON.parse(line))
  })
  await link.connected
  return driver
}

afterEach(() => link.close())

describe('the line to the driver', () => {
  test('gives every order its own answer, in whatever pieces it comes', async () => {
    await driverThat((driver, { id, command }) => {
      const answer = `${JSON.stringify({ id, problem: command })}\n`
      driver.write(answer.slice(0, 5))
      driver.write(answer.slice(5))
    })
    const answers = await Promise.all([link.send('one', QUICK), link.send('two', QUICK)])
    expect(answers.map((answer) => answer.problem)).toEqual(['one', 'two'])
  })

  test('hands an answer without a number to the order that waits', async () => {
    await driverThat((driver) => driver.write('{"problem":"what?"}\n'))
    expect((await link.send('one', QUICK)).problem).toBe('what?')
  })

  test('fails the waiting order when the driver goes, and every later one', async () => {
    await driverThat((driver) => driver.destroy())
    await expect(link.send('one', QUICK)).rejects.toThrow(/driver/)
    await expect(link.send('two', QUICK)).rejects.toThrow(/driver/)
  })
})
