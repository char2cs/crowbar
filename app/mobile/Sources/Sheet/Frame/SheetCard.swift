import SwiftUI

struct SheetCard<Rows: View>: View {
  @ViewBuilder let rows: Rows
  @Environment(Look.self) private var look

  var body: some View {
    VStack(spacing: 0) {
      Group(subviews: rows) { SheetCardRows(rows: $0) }
    }
    .padding(.horizontal, Spacing.large)
    .background(look.raised, in: .rect(cornerRadius: Metric.cardCorner))
  }
}
