import AVFoundation

@testable import Crowbar

@MainActor
final class HandCamera {
  let access: AVAuthorizationStatus
  var allows = true
  var runs = true
  var whileAsking: () -> Void = {}
  private(set) var steps: [String] = []
  private(set) var read: CameraSource.Read = { _ in }

  init(access: AVAuthorizationStatus) {
    self.access = access
  }

  var source: CameraSource {
    CameraSource(
      access: { self.access },
      ask: { self.ask() },
      start: { self.start(read: $1) },
      stop: { self.steps.append("stop") }
    )
  }

  private func ask() -> Bool {
    steps.append("ask")
    whileAsking()
    return allows
  }

  private func start(read: @escaping CameraSource.Read) -> Bool {
    steps.append("start")
    self.read = read
    return runs
  }
}
