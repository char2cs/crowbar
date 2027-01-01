import SwiftUI

@testable import Crowbar

@MainActor
struct Sized {
  static let width: CGFloat = 330
  private static let room: CGFloat = 4000

  let textSize: DynamicTypeSize

  func height(_ view: some View) -> CGFloat {
    let drawn =
      view
      .crowbarUI()
      .environment(Look())
      .environment(SymbolShelf(.main))
      .dynamicTypeSize(textSize)
    return UIHostingController(rootView: drawn)
      .sizeThatFits(in: CGSize(width: Self.width, height: Self.room))
      .height
  }
}
