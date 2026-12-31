const PATIENCE_MS = 30_000

export class Signal {
  constructor() {
    this.watchers = new Set()
  }

  ring() {
    for (const watcher of [...this.watchers]) watcher()
  }

  until(what, condition, patience = PATIENCE_MS) {
    return new Promise((resolve, reject) => {
      const watch = { asking: false, again: false, last: null }
      const end = (settle, value) => {
        clearTimeout(limit)
        this.watchers.delete(look)
        settle(value)
      }
      const look = async () => {
        watch.again = true
        if (watch.asking) return
        watch.asking = true
        while (watch.again) {
          watch.again = false
          const found = await Promise.resolve()
            .then(condition)
            .catch((error) => {
              watch.last = error
              return null
            })
          if (found) return end(resolve, found)
        }
        watch.asking = false
      }
      const limit = setTimeout(() => {
        const why = watch.last ? `: ${watch.last.message}` : ''
        end(reject, new Error(`the computer never came to ${what}${why}`))
      }, patience)
      this.watchers.add(look)
      look()
    })
  }
}
