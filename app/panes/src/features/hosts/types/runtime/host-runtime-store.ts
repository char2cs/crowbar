import type { StoreApi, UseBoundStore } from 'zustand'
import type { HostRuntimeState } from '@/features/hosts/types/runtime/host-runtime-state'

export type HostRuntimeStore = UseBoundStore<StoreApi<HostRuntimeState>>
