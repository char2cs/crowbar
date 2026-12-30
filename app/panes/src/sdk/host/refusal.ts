import { PaneRequestError } from '../pane/pane-request-error.js'

const INVALID_PARAMS = 'InvalidParams'

export function refuse(message: string): Promise<never> {
  return Promise.reject(new PaneRequestError({ code: INVALID_PARAMS, message }))
}

export function isFilled(value: unknown): value is string {
  return typeof value === 'string' && value.trim() !== ''
}
