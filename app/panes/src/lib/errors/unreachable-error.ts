import { UserFacingError } from '@/lib/errors/user-facing-error'

export class UnreachableError extends UserFacingError {
  constructor(message: string, options?: ErrorOptions) {
    super(message, options)
    this.name = 'UnreachableError'
  }
}
