import { ANSWER, THREADS } from '../../computer/household.mjs'
import { id, row, words } from '../../driver/target.mjs'
import { lostIn, measuredIn, tellTrails, worstOf, wrongIn } from '../../film/trail.mjs'
import { start } from '../../moves/connect.mjs'
import { PAPER, inThread, openThread } from '../../moves/walk.mjs'

const MOST_APART = 1
const LEAST_FRAMES = 2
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
  const wrong = wrongIn(trails, MOST_APART)
  const isMeasured = measuredIn(trails).every((count) => count >= LEAST_FRAMES)
  if (!wrong.length && isMeasured) return
  const shown = wrong.length ? [worstOf(wrong)] : lostIn(trails).slice(0, 1)
  const kept = await Promise.all(shown.map(({ frame }) => filmed.picture(frame)))
  const told = [
    `${name}: ${tellTrails(trails, MOST_APART)}`,
    ...kept.map((file) => `kept: ${file}`),
  ]
  throw new Error(told.join('\n'))
}
