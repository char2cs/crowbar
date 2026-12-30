import SwiftUI

struct SchemeSide: View {
  let ground: Double
  let ink: Color
  @Environment(Look.self) private var look

  var body: some View {
    Color(white: ground)
      .overlay(alignment: .topLeading) { lines.padding(Spacing.medium) }
      .overlay(alignment: .bottomTrailing) {
        Circle()
          .fill(look.accent)
          .frame(width: Metric.statusDot, height: Metric.statusDot)
          .padding(Spacing.small)
      }
  }

  private var lines: some View {
    VStack(alignment: .leading, spacing: Spacing.snug) {
      Capsule()
        .fill(ink.opacity(Metric.strongEmphasis))
        .frame(width: Metric.longLine, height: Metric.lineHeight)
      Capsule()
        .fill(ink.opacity(Metric.dimEmphasis))
        .frame(width: Metric.shortLine, height: Metric.lineHeight)
    }
  }
}
