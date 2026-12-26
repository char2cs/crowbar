import * as React from 'react'
import type { SegmentedControlSize } from '@/components/ui/segmented-control/segmented-control-size'

export const SegmentedControlContext = React.createContext<SegmentedControlSize>('default')
