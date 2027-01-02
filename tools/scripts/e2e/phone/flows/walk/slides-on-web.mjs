import { ANSWER, BRANCHES, THREADS } from '../../computer/household.mjs'
import { id, row, says, words } from '../../driver/target.mjs'
import { isMeasuredBy, lostIn, tellTrails, worstOf, wrongIn } from '../../film/trail.mjs'
import { start } from '../../moves/connect.mjs'
import { openCode } from '../../moves/code.mjs'
import { PAPER, inThread, openBranch, openThread } from '../../moves/walk.mjs'

const MOST_APART = 1
const LEAST_ALL_THE_WAY = [2, 2, 2]
const LEAST_HALF_WAY = [2, 2, 0]
const LEAST_WHILE_THE_TITLE_IS_SEEN = [2, 0, 0]
const TO_STAND = 0.3
const [LAMP] = BRANCHES
const REVIEW = { idStart: 'tab ', label: 'Review' }
const CHAT = { ours: inThread(THREADS.finished), web: words(ANSWER) }
const TAB = { ours: REVIEW, web: says('Conversation') }

export default {
  name: 'slides-on-web',
  async run(scene) {
    await start(scene)
    await slideTheChat(scene)
    await slideTheTab(scene)
  },
}

async function slideTheChat(scene) {
  const { phone } = scene
  const least = LEAST_WHILE_THE_TITLE_IS_SEEN
  await openThread(phone, THREADS.finished)
  await phone.see(PAPER)
  await inStep(scene, { ...CHAT, least, name: 'half-way-and-back' }, async () => {
    await phone.slide('right', { returns: true, rests: TO_STAND })
    await phone.see(CHAT.ours)
  })
  await inStep(scene, { ...CHAT, least, name: 'to-the-code-and-back' }, async () => {
    await phone.slide('left')
    await phone.see(id('title-code'))
    await phone.slide('right')
    await phone.see(PAPER)
  })
  await inStep(scene, { ...CHAT, least, name: 'back-to-the-list' }, async () => {
    await phone.slide('right')
    await phone.see(row(THREADS.finished))
  })
}

async function slideTheTab(scene) {
  const { phone } = scene
  await openBranch(phone, LAMP)
  await openCode(phone)
  await phone.tap(id('open git.review'))
  await phone.see({ ...REVIEW, state: 'selected' })
  await phone.see(TAB.web)
  const halfWay = { ...TAB, least: LEAST_HALF_WAY, name: 'a-tab-half-way-and-back' }
  await inStep(scene, halfWay, async () => {
    await phone.slide('right', { returns: true, rests: TO_STAND })
    await phone.see(id('title-code'))
  })
  const allTheWay = { ...TAB, least: LEAST_ALL_THE_WAY, name: 'a-tab-to-the-thread-and-back' }
  await inStep(scene, allTheWay, async () => {
    await phone.slide('right')
    await phone.see(PAPER)
    await phone.slide('left')
    await phone.see(id('title-code'))
  })
}

async function inStep({ phone, film }, { name, least, ...parts }, slide) {
  phone.step(`film the slide ${name}`)
  const { area } = await phone.list()
  const ours = (await phone.read(parts.ours)).area
  const web = (await phone.read(parts.web)).area
  const filmed = film(name)
  await filmed.start()
  await slide().finally(() => filmed.stop())
  const trails = await filmed.trails({ ours, web, points: area.width })
  const wrong = wrongIn(trails, MOST_APART)
  if (!wrong.length && isMeasuredBy(trails, least)) return
  const shown = wrong.length ? [worstOf(wrong)] : lostIn(trails).slice(0, 1)
  const kept = await Promise.all(shown.map(({ frame }) => filmed.picture(frame)))
  const told = [
    `${name}: ${tellTrails(trails, MOST_APART)}`,
    `to be measured at least: ${least.join(', ')}`,
    ...kept.map((file) => `kept: ${file}`),
  ]
  throw new Error(told.join('\n'))
}
