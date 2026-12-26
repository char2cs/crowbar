export interface ProbeScope {
  wants(hostId: string): boolean
  follow(onChange: VoidFunction): VoidFunction
}
