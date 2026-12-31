import { expect, test } from 'bun:test'
import { DriverLink } from '../driver/link.mjs'
import { playWithin } from './limit.mjs'

const never = () => new Promise(() => {})
const SHORT = 0.0001

function phoneAt(step) {
  return { link: new DriverLink(), said: ['launch the app', step] }
}

test('a flow that hangs ends after its own limit and says where, and the driver is given up', async () => {
  const phone = phoneAt('wait until label “Rename” is there')
  await expect(playWithin(phone, { minutes: SHORT, run: never })).rejects.toThrow(
    `did not end within ${SHORT} minutes at: wait until label “Rename” is there`,
  )
  expect(phone.link.gone).toBeTruthy()
})

test('a flow that waits for something else ends when the driver goes', async () => {
  const phone = phoneAt('film the slide')
  const played = playWithin(phone, { run: never })
  phone.link.lose('the driver hung up')
  await expect(played).rejects.toThrow('the driver hung up')
})

test.each([
  ['ends well', async () => {}, null],
  ['fails', async () => Promise.reject(new Error('no row')), 'no row'],
])('a flow that %s leaves the driver as it is', async (_, run, words) => {
  const phone = phoneAt('tap')
  const said = await playWithin(phone, { run }).then(
    () => null,
    (error) => error.message,
  )
  expect(said).toBe(words)
  expect(phone.link.gone).toBeNull()
})
