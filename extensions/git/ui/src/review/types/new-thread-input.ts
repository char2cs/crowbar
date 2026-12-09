import type { OpenThreadInput } from './open-thread-input'

export type NewThreadInput = Omit<OpenThreadInput, 'author' | 'isAgent'>
