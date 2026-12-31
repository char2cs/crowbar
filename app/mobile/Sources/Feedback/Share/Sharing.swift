import UIKit

@MainActor
final class Sharing {
  private let covers: Covers
  private weak var host: UIView?

  init(
    over covers: Covers,
    in host: UIView
  ) {
    self.covers = covers
    self.host = host
  }

  func share(_ request: ShareRequest) {
    let sheet = UIActivityViewController(
      activityItems: [request.file],
      applicationActivities: nil
    )
    sheet.popoverPresentationController?.sourceView = host
    sheet.popoverPresentationController?.sourceRect = request.anchor.rect
    sheet.completionWithItemsHandler = { [weak self, weak sheet] _, _, _, _ in
      if let sheet { self?.covers.leave(sheet) }
    }
    covers.put(sheet) {}
  }

  func lookUp(_ term: String) {
    covers.put(UIReferenceLibraryViewController(term: term)) {}
  }
}
