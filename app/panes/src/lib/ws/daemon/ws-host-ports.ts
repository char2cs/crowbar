export interface WsHostPorts {
  isLocalHost(hostId: string): boolean
  mayDial(hostId: string): boolean
  hasLocalDaemon(): boolean
  onHostReady(hostId: string, listener: VoidFunction): VoidFunction
  isHostLost(hostId: string): boolean
  onHostLost(hostId: string, listener: VoidFunction): VoidFunction
  onHostOutdated(hostId: string, listener: VoidFunction): VoidFunction
}
