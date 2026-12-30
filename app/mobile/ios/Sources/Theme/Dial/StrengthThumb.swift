import SwiftUI

struct StrengthThumb: View {
  static let width: CGFloat = 14

  private static let height: CGFloat = 42

  @Environment(Look.self) private var look

  var body: some View {
    Capsule().fill(look.text).frame(width: Self.width, height: Self.height)
  }
}
