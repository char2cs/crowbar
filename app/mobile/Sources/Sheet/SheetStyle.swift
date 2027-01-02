import UIKit

enum SheetStyle {
  case half, fitting, full, low

  private static let own = UISheetPresentationController.Detent.Identifier("own")
  private static let least = UISheetPresentationController.Detent.Identifier("least")
  private static let lowHeight: CGFloat = 560
  private static let lastLine: CGFloat = 16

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
    case .low: [.custom(identifier: Self.least, resolver: { lowest($0) }), .large()]
    }
  }

  @MainActor
  private func lowest(
    _ context: any UISheetPresentationControllerDetentResolutionContext
  ) -> CGFloat? {
    let line = UIFontMetrics(forTextStyle: .caption1)
      .scaledValue(for: Self.lastLine, compatibleWith: context.containerTraitCollection)
    let grown = max(0, line - Self.lastLine).rounded(.up)
    return min(context.maximumDetentValue, Self.lowHeight + grown)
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
