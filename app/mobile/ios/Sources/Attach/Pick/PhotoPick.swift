import PhotosUI
import UIKit
import UniformTypeIdentifiers

@MainActor
final class PhotoPick: NSObject, PHPickerViewControllerDelegate {
  let controller: PHPickerViewController
  private let box: PickBox
  private let done: (PickOutcome) -> Void

  init(
    into box: PickBox,
    done: @escaping (PickOutcome) -> Void
  ) {
    self.box = box
    self.done = done
    var wish = PHPickerConfiguration()
    wish.selectionLimit = 0
    wish.preferredAssetRepresentationMode = .compatible
    controller = PHPickerViewController(configuration: wish)
    super.init()
    controller.delegate = self
  }

  func picker(
    _ picker: PHPickerViewController,
    didFinishPicking results: [PHPickerResult]
  ) {
    Task { done(await read(results.map(\.itemProvider), from: picker)) }
  }

  private func read(
    _ providers: [NSItemProvider],
    from picker: UIViewController
  ) async -> PickOutcome {
    var files: [PickedFile] = []
    for provider in providers {
      if let file = await file(from: provider) { files.append(file) }
    }
    return PickOutcome(controller: picker, files: files, failed: providers.count - files.count)
  }

  private func file(from provider: NSItemProvider) async -> PickedFile? {
    let isMovie = provider.hasItemConformingToTypeIdentifier(UTType.movie.identifier)
    let type = isMovie ? UTType.movie : UTType.image
    let box = box
    return await withCheckedContinuation { reader in
      _ = provider.loadFileRepresentation(
        forTypeIdentifier: type.identifier,
        completionHandler: Self.keep(in: box, for: reader)
      )
    }
  }

  private nonisolated static func keep(
    in box: PickBox,
    for reader: CheckedContinuation<PickedFile?, Never>
  ) -> @Sendable (URL?, (any Error)?) -> Void {
    { url, _ in reader.resume(returning: url.flatMap { try? box.keep($0) }) }
  }
}
