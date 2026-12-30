import UIKit

@MainActor
final class Ticks {
  private lazy var selection = UISelectionFeedbackGenerator()
  private lazy var light = UIImpactFeedbackGenerator(style: .light)
  private lazy var notice = UINotificationFeedbackGenerator()

  func play(_ tick: Tick) {
    switch tick {
    case .selection: selection.selectionChanged()
    case .light: light.impactOccurred()
    case .success: notice.notificationOccurred(.success)
    case .refusal: notice.notificationOccurred(.error)
    }
  }
}
