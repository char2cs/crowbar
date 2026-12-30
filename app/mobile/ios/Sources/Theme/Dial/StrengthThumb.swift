import SwiftUI

struct StrengthThumb: View {
  private static let height: CGFloat = 42

  @Environment(Look.self) private var look

  var body: some View {
    Capsule().fill(look.text).frame(width: StrengthRail.thumb, height: Self.height)
  }
}
