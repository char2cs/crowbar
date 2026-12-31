import PhotosUI
import UIKit
import UniformTypeIdentifiers

@MainActor
final class PhotoPick: NSObject, PHPickerViewControllerDelegate {
  typealias Keep = @Sendable (URL) throws -> PickedFile

  let controller: PHPickerViewController
  private let keep: Keep
  private let done: (PickOutcome) -> Void
  private var loading: Task<Void, Never>?
  private var progress: Progress?

  init(
    _ wish: PHPickerConfiguration,
    keep: @escaping Keep,
    done: @escaping (PickOutcome) -> Void
  ) {
    self.keep = keep
    self.done = done
    var wish = wish
    wish.preferredAssetRepresentationMode = .compatible
    controller = PHPickerViewController(configuration: wish)
    super.init()
    controller.delegate = self
  }

  func picker(
    _ picker: PHPickerViewController,
    didFinishPicking results: [PHPickerResult]
  ) {
    load(results.map(\.itemProvider))
  }

  func load(_ providers: [NSItemProvider]) {
    loading = Task {
      let outcome = await read(providers)
      if !Task.isCancelled { done(outcome) }
    }
  }

  func stop() {
    loading?.cancel()
    progress?.cancel()
  }

  private func read(_ providers: [NSItemProvider]) async -> PickOutcome {
    var files: [PickedFile] = []
    for provider in providers where !Task.isCancelled {
      if let file = await file(from: provider) { files.append(file) }
    }
    return PickOutcome(controller: controller, files: files, failed: providers.count - files.count)
  }

  private func file(from provider: NSItemProvider) async -> PickedFile? {
    let isMovie = provider.hasItemConformingToTypeIdentifier(UTType.movie.identifier)
    let type = isMovie ? UTType.movie : UTType.image
    let keep = keep
    return await withCheckedContinuation { reader in
      progress = provider.loadFileRepresentation(
        forTypeIdentifier: type.identifier,
        completionHandler: Self.keep(keep, for: reader)
      )
    }
  }

  private nonisolated static func keep(
    _ keep: @escaping Keep,
    for reader: CheckedContinuation<PickedFile?, Never>
  ) -> @Sendable (URL?, (any Error)?) -> Void {
    { url, _ in reader.resume(returning: url.flatMap { try? keep($0) }) }
  }
}
