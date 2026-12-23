import { newThread, showSpace, shownThread, untilActive } from '../lib/ui.mjs'
import { assert, assertEqual } from '../lib/wait.mjs'

const THREADS = 4
const ROUNDS = 3
const THREAD_STATE = /\/(files|git|review)(\/|\?|$)|\/threads(\?|$)|\/threads\/[^/]+(\?|$)/

const recordFetches = () => {
  if (!window.__e2eFetch) {
    window.__e2eFetch = []
    const original = window.fetch
    window.fetch = function (input, init) {
      window.__e2eFetch.push(String(typeof input === 'string' ? input : (input.url ?? input)))
      return original.call(this, input, init)
    }
  }
  window.__e2eFetch.length = 0
  return true
}
const fetched = () => [...window.__e2eFetch]

const watchMounts = () => {
  const structural = '[data-workspace-slot],[data-view-root],[data-chat-view],[data-pane-container]'
  const count = (nodes) =>
    [...nodes]
      .filter((node) => node.nodeType === 1)
      .reduce(
        (n, node) =>
          n + Number(node.matches(structural)) + node.querySelectorAll(structural).length,
        0,
      )
  const seen = { mounts: 0, unmounts: 0 }
  new MutationObserver((records) => {
    for (const record of records) {
      seen.mounts += count(record.addedNodes)
      seen.unmounts += count(record.removedNodes)
    }
  }).observe(document.body, { childList: true, subtree: true })
  window.__e2eMounts = seen
  return true
}

export default {
  name: 'thread-switch',
  async run({ d, space }) {
    const threads = []
    await d.eval(recordFetches)
    for (let i = 0; i < THREADS; i++)
      threads.push(await newThread(d, await space(`switch-${i}`)))
    const warmup = (await d.eval(fetched)).filter((url) => THREAD_STATE.test(url))
    assert(warmup.length > 0, 'opening cold threads must be observed fetching thread state')

    for (const thread of threads) {
      await showSpace(d, thread.spaceId)
      await untilActive(d, thread.id)
    }

    await d.eval(recordFetches)
    await d.eval(watchMounts)
    for (let round = 0; round < ROUNDS; round++) {
      for (const thread of threads) {
        await showSpace(d, thread.spaceId)
        await untilActive(d, thread.id)
      }
    }
    const refetched = (await d.eval(fetched)).filter((url) => THREAD_STATE.test(url))
    assertEqual(refetched, [], 'switching among warm threads refetches no files/git/review/threads')
    assertEqual(
      await d.eval(() => window.__e2eMounts),
      { mounts: 0, unmounts: 0 },
      'switching among warm threads must not mount or unmount anything',
    )
    assertEqual(await shownThread(d), threads.at(-1).id, 'the last switch landed')
  },
}
