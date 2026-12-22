import { page } from './page-api.js'

export const events = {
  on(name: string, handler: (payload: unknown) => void): () => void {
    return page().subscribe(name, handler)
  },
}
