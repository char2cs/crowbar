import type { OpenThreadInput } from '@/review/thread/model/open-thread-input'

export type NewThreadInput = Omit<OpenThreadInput, 'author' | 'isAgent'>
