import UIKit

enum SheetStyle {
  case half, full, clear

  private static let low = UISheetPresentationController.Detent.Identifier("low")
  private static let lowHeight: CGFloat = 560

  @MainActor
  func dress(_ controller: UIViewController) {
    controller.modalPresentationStyle = .formSheet
    guard let sheet = controller.sheetPresentationController else { return }
    sheet.prefersGrabberVisible = true
    sheet.prefersScrollingExpandsWhenScrolledToEdge = false
    sheet.detents = detents
    if self == .clear { sheet.largestUndimmedDetentIdentifier = Self.low }
  }

  @MainActor private var detents: [UISheetPresentationController.Detent] {
    switch self {
    case .half: [.medium(), .large()]
    case .full: [.large()]
    case .clear:
      [.custom(identifier: Self.low) { min($0.maximumDetentValue, Self.lowHeight) }, .large()]
    }
  }
}
