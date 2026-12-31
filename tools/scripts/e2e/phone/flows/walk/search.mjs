import { SPACES, THREADS } from '../../computer/household.mjs'
import { button, found, id, row, says } from '../../driver/target.mjs'
import { chosenSpace, start } from '../../moves/connect.mjs'
import { FIELD, searchFor } from '../../moves/search.mjs'
import { THREAD_BACK, inThread } from '../../moves/walk.mjs'

const NOTHING = 'giraffe'

export default {
  name: 'search',
  family: 'iPhone',
  async run(scene) {
    const { phone, household } = scene
    const [studio, garden] = SPACES.map((name) => household.spaces[name])
    await start(scene)
    await searchFor(phone, NOTHING)
    await phone.see(says(`No thread matches “${NOTHING}”.`))
    await phone.tap(button('Clear'))
    await phone.see(says('Recent'))
    await phone.type('tomatoes')
    phone.step('open a result in another space')
    await phone.see(found(THREADS.elsewhere))
    await phone.tap(found(THREADS.elsewhere))
    await phone.see(inThread(THREADS.elsewhere))
    await phone.tap(THREAD_BACK)
    await phone.see(chosenSpace(garden))
    await phone.see(row(THREADS.elsewhere))
    await phone.seeGone(FIELD)
    phone.step('come back')
    await phone.tap(id(`space ${studio}`))
    await phone.see(chosenSpace(studio))
    await phone.see(row(THREADS.resting))
  },
}
