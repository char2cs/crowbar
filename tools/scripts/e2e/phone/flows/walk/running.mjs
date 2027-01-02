import { SPACES, THREADS } from '../../computer/household.mjs'
import { middleOf } from '../../driver/phone.mjs'
import { KEYBOARD, button, id, row, words } from '../../driver/target.mjs'
import { assertEqual } from '../../../lib/wait.mjs'
import {
  CARD,
  LOWER,
  NEW_THREAD,
  RAISE,
  SEARCH,
  WAITING,
  WORKING,
  cardHas,
  lower,
  raiseByHand,
  raiseByTheChevron,
  rowsOnTheCard,
  running,
  runningAs,
  swipeOnTheCard,
} from '../../moves/card.mjs'
import { chosenSpace, connectByLink, start } from '../../moves/connect.mjs'
import { ATTIC, DUSTY, furnish, hostsOn } from '../../moves/hosts.mjs'
import { THREAD_BACK, inThread, openHosts } from '../../moves/walk.mjs'

const [STUDIO, GARDEN] = SPACES
const CELLAR = 'Cellar'
const BOTTLES = 'Count the bottles'
const MORE = ['Rake the gravel', 'Fold the chairs', 'Oil the hinges']
const A_HIT = 'gate'
const NO_HIT = 'zebra'
const DONE = 'It is done.'
const ROWS = 4
const A_TAP = 0.06
const WAITS = `${THREADS.asking}: ${WAITING}`
const WORKS = `${THREADS.working}: ${WORKING}`

export default {
  name: 'running',
  minutes: 8,
  async run(scene) {
    const { phone, agent, household } = scene
    const cellar = { spaceId: await household.space(CELLAR) }
    const below = await agent.start(cellar, BOTTLES)
    await start(scene)
    await cardHas(phone, [WAITS, WORKS])
    const more = await startMore(scene)
    await isRaised(phone)
    await searches(phone)
    await opensAThread(scene)
    await pagesTheSpaces(scene)
    await endsOneByOne(scene, [...more, household.threads.asking], below)
    await closesWithTheComputer(scene)
    await goesWithTheComputer(scene)
  },
}

async function startMore({ phone, agent, household }) {
  phone.step('more than three are at work')
  const studio = { spaceId: household.spaces[STUDIO] }
  const more = []
  for (const title of MORE) more.push(await agent.start(studio, title))
  await phone.see(running('2 more running'))
  const rows = rowsOnTheCard(await phone.list())
  assertEqual([rows.length, rows[0]], [ROWS, WAITS], 'three and the rest, the one that waits first')
  return more
}

async function isRaised(phone) {
  phone.step('the chevron raises the card and lowers it')
  await raiseByTheChevron(phone)
  for (const title of [THREADS.working, ...MORE, BOTTLES]) await phone.see(running(title))
  await lower(phone)
  await phone.seeGone(running(BOTTLES))
  phone.step('a finger pulls it up')
  await raiseByHand(phone)
}

async function searches(phone) {
  phone.step('search the working threads')
  await phone.tap(SEARCH)
  await phone.see(KEYBOARD)
  await phone.type(A_HIT)
  await phone.seeGone(running(THREADS.working))
  await phone.see(running(THREADS.asking))
  await phone.erase(A_HIT.length)
  await phone.see(running(THREADS.working))
  await phone.type(NO_HIT)
  await phone.see(words(`No working thread matches “${NO_HIT}”.`))
  await phone.seeGone(running(THREADS.asking))
  await phone.erase(NO_HIT.length)
  await phone.see(running(THREADS.asking))
}

async function opensAThread({ phone, household }) {
  phone.step('open a thread from the card, and find the card as it was')
  await phone.tap(running(THREADS.asking))
  await phone.see(inThread(THREADS.asking))
  await phone.seeGone(CARD)
  await phone.tap({ says: 'Allow', role: 'button' })
  assertEqual((await household.answered).status, 200, 'the agent has its answer')
  await phone.tap(THREAD_BACK)
  await phone.see(LOWER)
  await phone.see(SEARCH)
  await phone.see(runningAs(THREADS.asking, WORKING))
  await lower(phone)
}

async function pagesTheSpaces({ phone, household }) {
  phone.step('a swipe on the closed card turns to the next space')
  await swipeOnTheCard(phone, 'left')
  await phone.see(chosenSpace(household.spaces[GARDEN]))
  await cardHas(phone, [`6 in ${STUDIO} and ${CELLAR}`])
  await swipeOnTheCard(phone, 'right')
  await phone.see(chosenSpace(household.spaces[STUDIO]))
}

async function endsOneByOne({ phone, agent, household }, most, below) {
  for (const thread of most) await agent.finish(thread, DONE)
  await cardHas(phone, [WORKS])
  await agent.finish(household.threads.working, DONE)
  await cardHas(phone, [`1 in ${CELLAR}`])
  await agent.finish(below, DONE)
  await cardHas(phone, [])
  await phone.see(NEW_THREAD)
  await raiseByTheChevron(phone)
  await phone.see(words('Nothing is running.'))
  await lower(phone)
}

async function closesWithTheComputer(scene) {
  const { phone } = scene
  phone.step('another computer closes the card')
  const attic = await furnish(scene)
  await connectByLink(scene, await attic.computer.link())
  await phone.tap(button(`Open ${ATTIC}`))
  await phone.see(chosenSpace(attic.spaceId))
  await phone.see(row(DUSTY))
  if (!(await phone.has(id('rail-settings')))) await openHosts(phone)
  const [first] = await hostsOn(phone)
  await raiseByHand(phone)
  await phone.move([{ speed: 1, points: [{ ...middleOf(first), lies: A_TAP }] }])
  await phone.see(row(THREADS.resting))
  await phone.seeGone(LOWER)
  await phone.seeGone(SEARCH)
  await phone.see(RAISE)
}

async function goesWithTheComputer({ phone, computer }) {
  phone.step('a computer that is away has no card')
  await computer.sleep()
  await phone.seeGone(CARD)
  await phone.see(row(THREADS.resting))
  await computer.wake()
  await phone.see(CARD)
}
