import SwiftUI

struct WholeText: View {
  private static let place = "\u{200B}"

  let text: String
  @Environment(\.dynamicTypeSize) private var textSize

  static func breakable(_ text: String) -> String {
    text.replacing(#/:(?=\d{3,5}(?!\d))/#, with: "\(place):")
  }

  var body: some View {
    Text(textSize.isAccessibilitySize ? Self.breakable(text) : text)
      .fixedSize(horizontal: false, vertical: textSize.isAccessibilitySize)
      .accessibilityLabel(text)
  }
}
