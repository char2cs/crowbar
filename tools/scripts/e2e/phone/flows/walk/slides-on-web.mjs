import { THREADS } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { id, row } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { tellTrails, worstOf } from '../../film/trail.mjs'
import { start } from '../../moves/connect.mjs'
import { PAPER, inThread, openThread } from '../../moves/walk.mjs'

const MOST_APART = 1
const LEAST_FRAMES = 5
const ON_THE_PAGE = 0.5
const TO_STAND = 0.3

export default {
  name: 'slides-on-web',
  family: 'iPhone',
  async run(scene) {
    const { phone } = scene
    await start(scene)
    await openThread(phone, THREADS.finished)
    await phone.see(PAPER)
    await inStep(scene, 'half-way-and-back', async () => {
      await phone.slide('right', { returns: true, rests: TO_STAND })
      await phone.see(inThread(THREADS.finished))
    })
    await inStep(scene, 'to-the-code-and-back', async () => {
      await phone.slide('left')
      await phone.see(id('title-code'))
      await phone.slide('right')
      await phone.see(PAPER)
    })
    await inStep(scene, 'back-to-the-list', async () => {
      await phone.slide('right')
      await phone.see(row(THREADS.finished))
    })
  },
}

async function inStep({ phone, film }, name, slide) {
  phone.step(`film the slide ${name}`)
  const { area } = await phone.list()
  const ours = middleOf(await phone.read({ idStart: 'title-' })).y
  const web = area.y + area.height * ON_THE_PAGE
  const filmed = film(name)
  await filmed.start()
  await slide().finally(() => filmed.stop())
  const trails = await filmed.trails({ ours, web, points: area.width })
  assert(trails.length >= LEAST_FRAMES, `${name}: the film shows the page slide`)
  const most = Math.max(...trails.map((trail) => trail.apart))
  if (most <= MOST_APART) return
  const worst = worstOf(trails)
  throw new Error(
    [
      `${name}: the web page is up to ${most.toFixed(1)} points away: ${tellTrails(trails, MOST_APART)}`,
      `frame ${worst.frame} is kept as ${await filmed.picture(worst.frame)}`,
    ].join('\n'),
  )
}
