import { newThread, showSpace, shownThread, untilActive } from '../lib/ui.mjs'
import { assert, assertEqual } from '../lib/wait.mjs'

const THREADS = 4
const ROUNDS = 3
const TIME_BUDGET_MS = 600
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

const startSwitching = (threads) => {
  const run = { done: false, times: [], failures: [] }
  let i = 0
  const next = () => {
    if (i >= threads.length) {
      run.done = true
      return
    }
    const { id, spaceId, view } = threads[i++]
    const started = performance.now()
    location.hash = `#/ide/${spaceId}`
    const poll = () => {
      const slot = document.querySelector('[data-workspace-slot][data-active="true"]')
      const shown = document.querySelector('[data-view-root]:not([data-parked-view])')
      if (slot?.dataset.workspaceSlot === id && shown?.dataset.viewRoot === view) {
        run.times.push(Math.round(performance.now() - started))
        requestAnimationFrame(next)
      } else if (performance.now() - started > 5000) {
        run.failures.push(id)
        requestAnimationFrame(next)
      } else requestAnimationFrame(poll)
    }
    requestAnimationFrame(poll)
  }
  window.__e2eSwitching = run
  next()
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
      thread.view = await d.until(
        `thread ${thread.id} to have a shown view`,
        () => document.querySelector('[data-view-root]:not([data-parked-view])')?.dataset.viewRoot,
      )
    }

    const mounted = await d.eval(() => document.querySelectorAll('[data-view-root]').length)
    assert(mounted >= THREADS, `every thread's view stays mounted (saw ${mounted})`)

    await d.eval(recordFetches)
    await d.eval(watchMounts)
    const order = Array.from({ length: ROUNDS }, () => threads).flat()
    await d.eval(startSwitching, order)
    const run = await d.until(
      'the switching run to finish',
      () => (window.__e2eSwitching.done ? window.__e2eSwitching : null),
      null,
      { timeout: 120_000 },
    )
    assertEqual(run.failures, [], 'every switch must make its thread visible')
    assertEqual(run.times.length, order.length, 'every switch was timed')
    const slowest = Math.max(...run.times)
    console.log(`    thread-switch: ${run.times.length} switches, max ${slowest}ms`)
    assert(slowest < TIME_BUDGET_MS, `slowest switch ${slowest}ms exceeds ${TIME_BUDGET_MS}ms`)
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
