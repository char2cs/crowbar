import UIKit

@MainActor
final class Camera {
  let view: CameraView
  private(set) var opening: Task<Void, Never>?
  private let source: CameraSource
  private let say: Message.Say
  private var inSight: Set<String> = []

  init(
    in host: UIView,
    source: CameraSource,
    say: @escaping Message.Say
  ) {
    self.source = source
    self.say = say
    view = CameraView(in: host)
  }

  func show(_ request: CameraRequest) {
    view.follow(request)
    guard opening == nil else { return }
    opening = Task { [weak self] in await self?.open() }
  }

  func close() {
    guard let opening else { return }
    opening.cancel()
    self.opening = nil
    inSight = []
    source.stop()
    view.disappear()
  }

  private func open() async {
    let isAllowed = await isAllowed()
    guard !Task.isCancelled else { return }
    guard isAllowed else { return say(.cameraRefused) }
    let runs = await source.start(view.preview) { [weak self] in self?.read($0) }
    guard !Task.isCancelled else { return }
    guard runs else { return say(.cameraRefused) }
    view.appear()
  }

  private func isAllowed() async -> Bool {
    switch source.access() {
    case .authorized: true
    case .notDetermined: await source.ask()
    default: false
    }
  }

  private func read(_ texts: Set<String>) {
    guard opening != nil else { return }
    let new = texts.subtracting(inSight)
    inSight = texts
    for text in new.sorted() { say(.readCode(text: text)) }
  }
}
