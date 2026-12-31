import { askHook, hook } from '../../lib/fixture.mjs'
import { STUB_PROVIDER_ID } from '../../lib/stub-provider.mjs'

const GONE = 404

const pathOf = ({ spaceId, id }) => `/v1/spaces/${spaceId}/threads/${id}`

export class Agent {
  constructor({ daemon, home, news }) {
    this.daemon = daemon
    this.home = home
    this.news = news
  }

  async start(place, prompt) {
    const thread = await this.daemon.post(`/v1/spaces/${place.spaceId}/threads`, {
      id: crypto.randomUUID(),
      folder: place.folderId ?? '',
      provider: STUB_PROVIDER_ID,
      prompt,
    })
    return this.pickUp({ id: thread.id, spaceId: place.spaceId }, prompt)
  }

  async rest(place, title) {
    const { id } = await this.daemon.post(`/v1/spaces/${place.spaceId}/threads`, {
      id: crypto.randomUUID(),
      folder: place.folderId ?? '',
      provider: STUB_PROVIDER_ID,
    })
    const thread = { id, spaceId: place.spaceId, title }
    await this.daemon.post(`${pathOf(thread)}/rename`, { title })
    return thread
  }

  async pickUp(thread, prompt) {
    await this.news.follow(`chat:${thread.id}`)
    const runnerId = await this.news.until(`run the thread “${prompt}”`, async () => {
      return (await this.thread(thread)).liveRunnerId || null
    })
    const running = {
      ...thread,
      title: prompt,
      runnerId,
      session: `s-${runnerId}`,
      turn: 0,
    }
    await this.tell(running, 'session_start', {})
    await this.tell(running, 'user_prompt', { prompt })
    return running
  }

  thread(thread) {
    return this.daemon.get(pathOf(thread))
  }

  async placeOf({ spaceId, id }) {
    const listed = await this.daemon.get(`/v1/spaces/${spaceId}/threads`)
    return listed.find((thread) => thread.id === id)?.folderId ?? ''
  }

  staysIn(thread, folderId) {
    const isThere = async () => (await this.placeOf(thread)) === folderId
    return this.news.until(`keep “${thread.title}” in the folder “${folderId}”`, isThere)
  }

  tell(thread, event, payload) {
    const told = { session_id: thread.session, ...payload }
    return hook(this.daemon, this.home, thread, event, told)
  }

  write(thread, text, index = 0) {
    return this.tell(thread, 'message_delta', {
      turn_id: `t-${thread.turn}`,
      message_id: `m-${thread.turn}`,
      index,
      final: false,
      delta: text,
    })
  }

  finish(thread, text) {
    thread.turn += 1
    return this.tell(thread, 'turn_stop', { last_assistant_message: text })
  }

  fail(thread, reason) {
    return this.tell(thread, 'turn_failed', { reason, message: reason })
  }

  ask(thread, command) {
    const question = {
      session_id: thread.session,
      prompt_id: crypto.randomUUID(),
      tool_name: 'Bash',
      tool_input: { command },
    }
    return askHook(this.daemon, this.home, thread, 'permission', question)
  }

  async messages(thread) {
    const texts = []
    for (let row = 1; ; row += 1) {
      const answer = await this.daemon.call('GET', `${pathOf(thread)}/rows/${row}`)
      if (answer.status === GONE) return texts
      const { kind, body } = answer.json.data
      if (kind === 'user_message') texts.push(body.text)
    }
  }
}
