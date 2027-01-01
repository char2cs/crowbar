import { ANSWER, THREADS } from '../../computer/household.mjs'
import { id, row, words } from '../../driver/target.mjs'
import { assert } from '../../../lib/wait.mjs'
import { movingIn, tellTrails, worstOf, wrongIn } from '../../film/trail.mjs'
import { start } from '../../moves/connect.mjs'
import { PAPER, inThread, openThread } from '../../moves/walk.mjs'

const MOST_APART = 1
const LEAST_FRAMES = 5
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
  const ours = (await phone.read(inThread(THREADS.finished))).area
  const web = (await phone.read(words(ANSWER))).area
  const filmed = film(name)
  await filmed.start()
  await slide().finally(() => filmed.stop())
  const trails = await filmed.trails({ ours, web, points: area.width })
  const told = tellTrails(trails, MOST_APART)
  assert(movingIn(trails).length >= LEAST_FRAMES, `${name}: the slide is measured: ${told}`)
  if (!wrongIn(trails, MOST_APART).length) return
  const { frame } = worstOf(trails)
  const kept = await filmed.picture(frame)
  throw new Error(`${name}: ${told}\nframe ${frame} is kept as ${kept}`)
}
