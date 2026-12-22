import type { OpenThreadInput } from '@/review/thread/open-thread-input'

export type NewThreadInput = Omit<OpenThreadInput, 'author' | 'isAgent'>
