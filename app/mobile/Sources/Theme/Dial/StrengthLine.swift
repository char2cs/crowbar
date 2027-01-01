import SwiftUI

struct StrengthLine: View {
  private static let track: CGFloat = 16

  let share: Double
  let rail: StrengthRail
  @Environment(Look.self) private var look

  var body: some View {
    ZStack(alignment: .leading) {
      Capsule().fill(look.soft).frame(height: Self.track)
      WaveLine(share: share, rail: rail)
      StrengthThumb().offset(x: rail.offset(at: share))
    }
  }
}
