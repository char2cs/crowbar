import AVFoundation
import UIKit

@MainActor
final class Picks {
  private static let folder = "picked"

  private let covers: Covers
  private let say: Message.Say
  private let box: PickBox
  private var pick: NSObject?

  init(
    over covers: Covers,
    say: @escaping Message.Say
  ) {
    self.covers = covers
    self.say = say
    let kept = FileManager.default.temporaryDirectory
    box = PickBox(folder: kept.appendingPathComponent(Self.folder, isDirectory: true))
  }

  func open(_ source: AddSource) {
    switch source.opens {
    case .photos:
      let pick = PhotoPick(into: box) { [weak self] in self?.finish($0) }
      show(pick.controller, for: pick)
    case .files:
      let pick = FilePick(into: box) { [weak self] in self?.finish($0) }
      show(pick.controller, for: pick)
    case .camera:
      openCamera()
    case .nothing:
      say(.addFrom(source: source.id))
    }
  }

  private func openCamera() {
    let allowed = AVCaptureDevice.authorizationStatus(for: .video)
    guard UIImagePickerController.isSourceTypeAvailable(.camera),
      allowed != .denied,
      allowed != .restricted
    else { return say(.cameraRefused) }
    let pick = CameraPick(into: box) { [weak self] in self?.finish($0) }
    show(pick.controller, for: pick)
  }

  private func show(
    _ controller: UIViewController,
    for pick: NSObject
  ) {
    self.pick = pick
    covers.put(controller) { [weak self] in self?.pick = nil }
  }

  private func finish(_ outcome: PickOutcome) {
    covers.close(outcome.controller)
    pick = nil
    if !outcome.files.isEmpty { say(.addFiles(files: outcome.files)) }
    if outcome.failed > 0 { report(outcome.failed) }
  }

  private func report(_ failed: Int) {
    let title = failed == 1 ? "One file could not be read" : "\(failed) files could not be read"
    let alert = UIAlertController(title: title, message: nil, preferredStyle: .alert)
    alert.addAction(
      UIAlertAction(title: "OK", style: .default) { [weak self, weak alert] _ in
        if let alert { self?.covers.leave(alert) }
      }
    )
    covers.put(alert) {}
  }
}
