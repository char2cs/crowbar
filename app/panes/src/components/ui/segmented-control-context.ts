import * as React from 'react'
import type { SegmentedControlSize } from '@/components/ui/segmented-control-size'

export const SegmentedControlContext = React.createContext<SegmentedControlSize>('default')
