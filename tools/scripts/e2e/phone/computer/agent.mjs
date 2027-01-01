import { accepted, postHook, tokenFile } from '../../lib/fixture.mjs'
import { STUB_PROVIDER_ID } from '../../lib/stub-provider.mjs'

const GONE = 404

const pathOf = ({ spaceId, id }) => `/v1/spaces/${spaceId}/threads/${id}`

export class Agent {
  constructor({ daemon, home, news, machine }) {
    this.daemon = daemon
    this.home = home
    this.news = news
    this.machine = machine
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
    const [runnerId, token] = await this.news.until(`run the thread “${prompt}”`, () =>
      this.runnerOf(thread),
    )
    const running = {
      ...thread,
      title: prompt,
      runnerId,
      token,
      session: `s-${runnerId}`,
      turn: 0,
    }
    await this.tell(running, 'session_start', {})
    await this.hear(running, prompt)
    return running
  }

  async runnerOf(thread) {
    const { liveRunnerId: runnerId } = await this.thread(thread)
    if (!runnerId) return null
    const token = await this.machine.read(tokenFile(this.home, { runnerId }))
    return token ? [runnerId, token] : null
  }

  thread(thread) {
    return this.daemon.get(pathOf(thread))
  }

  async placeOf({ spaceId, id }) {
    const { threads } = await this.daemon.get(`/v1/spaces/${spaceId}/tree`)
    return threads.find((one) => one.thread === id)?.folderId ?? ''
  }

  staysIn(thread, folderId) {
    const isThere = async () => (await this.placeOf(thread)) === folderId
    return this.news.until(`keep “${thread.title}” in the folder “${folderId}”`, isThere)
  }

  async post(thread, event, payload) {
    const told = { session_id: thread.session, ...payload }
    return postHook(this.daemon, thread.token, thread, event, told)
  }

  async tell(thread, event, payload) {
    return accepted(event, await this.post(thread, event, payload))
  }

  hear(thread, prompt) {
    return this.tell(thread, 'user_prompt', { prompt })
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
      prompt_id: crypto.randomUUID(),
      tool_name: 'Bash',
      tool_input: { command },
    }
    return this.post(thread, 'permission', question).catch((error) => ({
      status: 0,
      text: String(error),
    }))
  }

  async messages(thread) {
    return (await this.arrived(thread)).map(({ text }) => text)
  }

  async arrived(thread) {
    const messages = []
    for (let row = 1; ; row += 1) {
      const answer = await this.daemon.call('GET', `${pathOf(thread)}/rows/${row}`)
      if (answer.status === GONE) return messages
      const { kind, body } = answer.json.data
      if (kind === 'user_message') messages.push({ row, ...body })
    }
  }
}
