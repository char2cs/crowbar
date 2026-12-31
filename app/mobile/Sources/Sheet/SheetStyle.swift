import UIKit

enum SheetStyle {
  case half, full, clear

  private static let fitting = UISheetPresentationController.Detent.Identifier("fitting")
  private static let low = UISheetPresentationController.Detent.Identifier("low")
  private static let lowHeight: CGFloat = 560

  @MainActor
  func dress(
    _ controller: UIViewController,
    in room: SheetRoom
  ) {
    controller.modalPresentationStyle = .formSheet
    guard let sheet = controller.sheetPresentationController else { return }
    sheet.prefersGrabberVisible = true
    sheet.prefersScrollingExpandsWhenScrolledToEdge = false
    sheet.detents = detents(in: room)
    room.sheet = sheet
    if self == .clear { sheet.largestUndimmedDetentIdentifier = Self.low }
  }

  @MainActor
  private func detents(in room: SheetRoom) -> [UISheetPresentationController.Detent] {
    switch self {
    case .half: [half(in: room), .large()]
    case .full: [.large()]
    case .clear:
      [.custom(identifier: Self.low) { min($0.maximumDetentValue, Self.lowHeight) }, .large()]
    }
  }

  @MainActor
  private func half(in room: SheetRoom) -> UISheetPresentationController.Detent {
    .custom(identifier: Self.fitting) { context in
      let medium = UISheetPresentationController.Detent.medium().resolvedValue(in: context)
      return medium.map { room.height(over: $0, most: context.maximumDetentValue) }
    }
  }
}
