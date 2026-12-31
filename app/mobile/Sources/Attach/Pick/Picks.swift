import AVFoundation
import PhotosUI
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
    box.clear()
  }

  func drop(_ paths: [String]) {
    box.drop(paths)
  }

  func open(_ source: AddSource) {
    switch source.opens {
    case .photos:
      openPhotos()
    case .files:
      let pick = FilePick(into: box) { [weak self] in self?.add($0) }
      show(pick.controller, for: pick)
    case .camera:
      openCamera()
    case .nothing:
      say(.addFrom(source: source.id))
    }
  }

  func open(_ request: PictureRequest) {
    let closed = Message.closed(id: request.id)
    var wish = PHPickerConfiguration()
    wish.filter = .images
    let pictures = PictureBox(
      box: box,
      types: request.types,
      fit: PictureFit(maxBytes: request.maxBytes)
    )
    let pick = PhotoPick(wish, keep: pictures.keep) { [weak self] outcome in
      self?.finish(outcome)
      self?.say(outcome.files.first.map { .picture(id: request.id, file: $0) } ?? closed)
    }
    show(pick.controller, for: pick) { [weak pick, say] in
      pick?.stop()
      say(closed)
    }
  }

  private func openPhotos() {
    var wish = PHPickerConfiguration()
    wish.selectionLimit = 0
    let pick = PhotoPick(wish, keep: box.keep) { [weak self] in self?.add($0) }
    show(pick.controller, for: pick) { [weak pick] in pick?.stop() }
  }

  private func openCamera() {
    let allowed = AVCaptureDevice.authorizationStatus(for: .video)
    guard UIImagePickerController.isSourceTypeAvailable(.camera),
      allowed != .denied,
      allowed != .restricted
    else { return say(.cameraRefused) }
    let pick = CameraPick(into: box) { [weak self] in self?.add($0) }
    show(pick.controller, for: pick)
  }

  private func show(
    _ controller: UIViewController,
    for pick: NSObject,
    left: @escaping @MainActor () -> Void = {}
  ) {
    guard self.pick == nil else { return }
    self.pick = pick
    covers.put(controller) { [weak self] in
      left()
      self?.pick = nil
    }
  }

  private func add(_ outcome: PickOutcome) {
    finish(outcome)
    if !outcome.files.isEmpty { say(.addFiles(files: outcome.files)) }
  }

  private func finish(_ outcome: PickOutcome) {
    covers.close(outcome.controller)
    pick = nil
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
