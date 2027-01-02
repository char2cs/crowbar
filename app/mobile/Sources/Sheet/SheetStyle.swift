import UIKit

enum SheetStyle {
  case half, fitting, full, low

  private static let own = UISheetPresentationController.Detent.Identifier("own")

  @MainActor
  func dress(
    _ controller: UIViewController,
    showing view: SheetView
  ) {
    controller.modalPresentationStyle = .formSheet
    guard let sheet = controller.sheetPresentationController else { return }
    sheet.prefersGrabberVisible = true
    sheet.prefersScrollingExpandsWhenScrolledToEdge = false
    sheet.detents = detents(of: SheetFit(view: view), in: sheet)
    guard self == .low else { return }
    sheet.largestUndimmedDetentIdentifier = Self.own
  }

  @MainActor
  private func detents(
    of fit: SheetFit,
    in sheet: UISheetPresentationController
  ) -> [UISheetPresentationController.Detent] {
    switch self {
    case .half: [.medium(), .large()]
    case .fitting, .low: [own(fit, in: sheet), .large()]
    case .full: [.large()]
    }
  }

  @MainActor
  private func own(
    _ fit: SheetFit,
    in sheet: UISheetPresentationController
  ) -> UISheetPresentationController.Detent {
    .custom(identifier: Self.own) { [weak sheet] context in
      let medium = UISheetPresentationController.Detent.medium().resolvedValue(in: context)
      guard let medium, let width = sheet?.containerView?.bounds.width else { return medium }
      let textSize = context.containerTraitCollection.preferredContentSizeCategory
      let needed = fit.height(within: width, at: textSize)
      let least = self == .low ? needed : max(medium, needed)
      return min(context.maximumDetentValue, least)
    }
  }
}
