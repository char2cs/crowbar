import { describe, expect, it } from 'vitest'
import { frontendTrace } from '@/lib/diagnostic/frontend-trace'

describe('frontendTrace', () => {
  it.each([[undefined], [{}], [{ filePath: '/a/b/c', n: 1 }], [{ path: 5 }]])(
    'accepts payload %j without returning anything',
    (payload) => {
      expect(frontendTrace('info', 'scope', 'message', payload)).toBeUndefined()
    },
  )
})
