import UIKit

@MainActor
struct Announcer {
  let post: @MainActor (NSAttributedString) -> Void

  init(
    post: @escaping @MainActor (NSAttributedString) -> Void = {
      UIAccessibility.post(notification: .announcement, argument: $0)
    }
  ) {
    self.post = post
  }

  func say(_ request: AnnounceRequest) {
    let polite: [NSAttributedString.Key: Any] = [
      .accessibilitySpeechAnnouncementPriority: UIAccessibilityPriority.low
    ]
    post(NSAttributedString(string: request.text, attributes: polite))
  }
}
