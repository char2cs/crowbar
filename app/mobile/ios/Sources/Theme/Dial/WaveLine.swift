import SwiftUI

struct WaveLine: View {
  private static let line: CGFloat = 7
  private static let rise = 0.7
  private static let strong = 0.62
  private static let faint = 0.3

  let share: Double
  let width: CGFloat
  @Environment(Look.self) private var look

  var body: some View {
    ZStack(alignment: .leading) {
      wave.foregroundStyle(look.text.opacity(Self.faint))
      wave.foregroundStyle(look.text.opacity(Self.strong))
        .mask(alignment: .leading) { Rectangle().frame(width: share * width) }
    }
    .padding(.horizontal, Self.line)
  }

  private var wave: some View {
    WavePath(height: share * Self.rise)
      .stroke(style: StrokeStyle(lineWidth: Self.line, lineCap: .round))
  }
}
