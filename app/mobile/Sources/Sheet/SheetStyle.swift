import UIKit

enum SheetStyle {
  case half, fitting, full, low

  private static let own = UISheetPresentationController.Detent.Identifier("own")
  private static let least = UISheetPresentationController.Detent.Identifier("least")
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
    guard self == .low else { return }
    sheet.largestUndimmedDetentIdentifier = Self.least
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
    case .low: [least(fit, in: sheet), .large()]
    }
  }

  @MainActor
  private func least(
    _ fit: SheetFit,
    in sheet: UISheetPresentationController
  ) -> UISheetPresentationController.Detent {
    .custom(identifier: Self.least) { [weak sheet] context in
      let width = sheet?.containerView?.bounds.width ?? context.maximumDetentValue
      let textSize = context.containerTraitCollection.preferredContentSizeCategory
      let needed = Self.lowHeight + fit.growth(within: width, at: textSize)
      return min(context.maximumDetentValue, needed)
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
