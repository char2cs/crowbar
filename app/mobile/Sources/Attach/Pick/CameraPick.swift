import UIKit

@MainActor
final class CameraPick: NSObject, UIImagePickerControllerDelegate, UINavigationControllerDelegate {
  private static let name = "Photo.jpg"

  let controller = UIImagePickerController()
  private let box: PickBox
  private let done: (PickOutcome) -> Void

  init(
    into box: PickBox,
    done: @escaping (PickOutcome) -> Void
  ) {
    self.box = box
    self.done = done
    super.init()
    controller.sourceType = .camera
    controller.delegate = self
  }

  func imagePickerController(
    _ picker: UIImagePickerController,
    didFinishPickingMediaWithInfo info: [UIImagePickerController.InfoKey: Any]
  ) {
    let image = info[.originalImage] as? UIImage
    let file = image.flatMap { try? box.keep($0, as: Self.name) }
    let files = file.map { [$0] } ?? []
    done(PickOutcome(controller: picker, files: files, failed: 1 - files.count))
  }

  func imagePickerControllerDidCancel(_ picker: UIImagePickerController) {
    done(PickOutcome(controller: picker, files: [], failed: 0))
  }
}
