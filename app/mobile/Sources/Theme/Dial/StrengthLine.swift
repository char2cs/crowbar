import SwiftUI

struct StrengthLine: View {
  private static let track: CGFloat = 16

  let share: Double
  let rail: StrengthRail
  @Environment(Look.self) private var look

  var body: some View {
    ZStack(alignment: .leading) {
      Capsule().fill(look.raised).frame(height: Self.track)
      WaveLine(share: share, width: rail.width)
      StrengthThumb().offset(x: rail.offset(at: share))
    }
  }
}
