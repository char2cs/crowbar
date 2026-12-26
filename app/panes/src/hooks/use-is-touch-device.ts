'use client'

import * as React from 'react'

function detectTouchDevice() {
  return 'ontouchstart' in window || navigator.maxTouchPoints > 0
}

export function useIsTouchDevice() {
  const [isTouchDevice, setIsTouchDevice] = React.useState(false)

  React.useEffect(() => {
    const onResize = () => setIsTouchDevice(detectTouchDevice())

    window.addEventListener('resize', onResize)
    onResize()

    return () => window.removeEventListener('resize', onResize)
  }, [])

  return isTouchDevice
}
