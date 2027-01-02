import SwiftUI

struct WaveLine: View {
  private static let line: CGFloat = 10
  private static let before = 0.62
  private static let after = 0.34

  let share: Double
  let rail: StrengthRail
  @Environment(Look.self) private var look

  private var reached: CGFloat { rail.middle(at: share) }

  var body: some View {
    ZStack {
      wave.foregroundStyle(look.text.opacity(Self.before))
        .mask(alignment: .leading) { Rectangle().frame(width: reached) }
      wave.foregroundStyle(look.text.opacity(Self.after))
        .mask(alignment: .trailing) { Rectangle().frame(width: rail.width - reached) }
    }
  }

  private var wave: some View {
    WavePath(share: share)
      .stroke(style: StrokeStyle(lineWidth: Self.line, lineCap: .round))
      .padding(.horizontal, Self.line)
  }
}
