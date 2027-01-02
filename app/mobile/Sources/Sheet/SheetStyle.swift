import UIKit

enum SheetStyle {
  case half, fitting, full, low

  private static let own = UISheetPresentationController.Detent.Identifier("own")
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
      let least = least(in: context)
      guard let least, let width = sheet?.containerView?.bounds.width else { return least }
      let textSize = context.containerTraitCollection.preferredContentSizeCategory
      let needed = fit.height(within: width, at: textSize)
      return min(context.maximumDetentValue, max(least, needed))
    }
  }

  @MainActor
  private func least(
    in context: any UISheetPresentationControllerDetentResolutionContext
  ) -> CGFloat? {
    guard self == .low else {
      return UISheetPresentationController.Detent.medium().resolvedValue(in: context)
    }
    return min(context.maximumDetentValue, Self.lowHeight)
  }
}
