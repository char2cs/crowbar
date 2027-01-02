import UIKit

enum SheetStyle {
  case half, fitting, full, clear

  private static let own = UISheetPresentationController.Detent.Identifier("own")
  private static let low = UISheetPresentationController.Detent.Identifier("low")
  private static let lowHeight: CGFloat = 560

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
    guard self == .clear else { return }
    sheet.largestUndimmedDetentIdentifier = Self.low
    controller.view.backgroundColor = .clear
  }

  @MainActor
  private func detents(
    of fit: SheetFit,
    in sheet: UISheetPresentationController
  ) -> [UISheetPresentationController.Detent] {
    switch self {
    case .half: [.medium(), .large()]
    case .fitting: [own(fit, in: sheet), .large()]
    case .full: [.large()]
    case .clear:
      [.custom(identifier: Self.low) { min($0.maximumDetentValue, Self.lowHeight) }, .large()]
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
      return min(context.maximumDetentValue, max(medium, needed))
    }
  }
}
