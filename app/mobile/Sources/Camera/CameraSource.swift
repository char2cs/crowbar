import AVFoundation

@MainActor
struct CameraSource {
  typealias Read = @MainActor (Set<String>) -> Void

  let access: @MainActor () -> AVAuthorizationStatus
  let ask: @MainActor () async -> Bool
  let start: @MainActor (CameraPreview, @escaping Read) async -> Bool
  let stop: @MainActor () -> Void
}
