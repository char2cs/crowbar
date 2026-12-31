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
    let content =
      view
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
