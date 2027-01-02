import SwiftUI
import UIKit

@MainActor
struct SheetFit {
  private static let margins: CGFloat = 16
  private static let widest: CGFloat = 500

  let view: SheetView

  func height(
    within width: CGFloat,
    at textSize: UIContentSizeCategory
  ) -> CGFloat {
    height(of: view, within: width, at: textSize)
  }

  func growth(
    within width: CGFloat,
    at textSize: UIContentSizeCategory
  ) -> CGFloat {
    guard case .theme(let theme) = view.model.content else { return 0 }
    let parts = view.dressed(ThemeParts(theme: theme, say: view.model.say))
    let usual = height(of: parts, within: width, at: .large)
    return max(0, height(of: parts, within: width, at: textSize) - usual)
  }

  private func height(
    of page: some View,
    within width: CGFloat,
    at textSize: UIContentSizeCategory
  ) -> CGFloat {
    let content =
      page
      .dynamicTypeSize(DynamicTypeSize(textSize) ?? .large)
      .fixedSize(horizontal: false, vertical: true)
    let measured = UIHostingController(rootView: content)
    measured.safeAreaRegions = []
    let room = CGSize(
      width: min(width - Self.margins, Self.widest),
      height: .greatestFiniteMagnitude
    )
    return measured.sizeThatFits(in: room).height.rounded(.up)
  }
}
