import { apiFetchRaw } from '@/lib/api/fetch'
import { ApiError } from '@/lib/errors/problem/api-error'

const HELLO = '/v1/hello?client-revision=1'
const SPOKEN_REVISION = 1
const UPGRADE_REQUIRED = 426
const NOT_FOUND = 404
const ONCE = { attempts: 1, baseDelayMs: 0, maxDelayMs: 0 }

type Greeting = 'up' | 'update-required'

interface HelloBody {
  success?: boolean
  data?: { 'min-client-revision'?: unknown }
}

function isNotAHello(err: unknown): boolean {
  if (!(err instanceof ApiError)) return false
  if (err.status === UPGRADE_REQUIRED) return true
  return err.status === NOT_FOUND && err.problem.code === 'internal'
}

function greetingOf(body: HelloBody): Greeting {
  const minimum = body.success ? body.data?.['min-client-revision'] : undefined
  return typeof minimum === 'number' && minimum <= SPOKEN_REVISION ? 'up' : 'update-required'
}

export async function sayHello(hostId: string, signal: AbortSignal): Promise<Greeting> {
  try {
    const res = await apiFetchRaw(HELLO, { signal }, ONCE, hostId)
    return greetingOf((await res.json()) as HelloBody)
  } catch (err) {
    if (err instanceof SyntaxError || isNotAHello(err)) return 'update-required'
    throw err
  }
}
