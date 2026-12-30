import UIKit
import UniformTypeIdentifiers

@MainActor
final class FilePick: NSObject, UIDocumentPickerDelegate {
  let controller: UIDocumentPickerViewController
  private let box: PickBox
  private let done: (PickOutcome) -> Void

  init(
    into box: PickBox,
    done: @escaping (PickOutcome) -> Void
  ) {
    self.box = box
    self.done = done
    controller = UIDocumentPickerViewController(forOpeningContentTypes: [.item], asCopy: true)
    super.init()
    controller.allowsMultipleSelection = true
    controller.delegate = self
  }

  func documentPicker(
    _ picker: UIDocumentPickerViewController,
    didPickDocumentsAt urls: [URL]
  ) {
    let files = urls.compactMap { try? box.keep($0) }
    done(PickOutcome(controller: picker, files: files, failed: urls.count - files.count))
  }

  func documentPickerWasCancelled(_ picker: UIDocumentPickerViewController) {
    done(PickOutcome(controller: picker, files: [], failed: 0))
  }
}
