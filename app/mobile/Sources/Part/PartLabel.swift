import SwiftUI

struct PartLabel: View {
  private static let gap: CGFloat = 2

  let title: String
  let detail: String?
  let icon: Symbol?
  var tone: Color?
  @Environment(Look.self) private var look

  var body: some View {
    GrowingStack(alignment: .leading, spacing: RowMetrics.gap) {
      icon.map { SymbolView($0, side: SymbolSize.large).frame(minWidth: RowMetrics.icon) }
      words
    }
    .accessibilityElement(children: .combine)
  }

  private var words: some View {
    VStack(alignment: .leading, spacing: Self.gap) {
      WholeText(text: title)
      detail.map { WholeText(text: $0).crowbarUI(.footnote).foregroundStyle(tone ?? look.quiet) }
    }
    .frame(maxWidth: .infinity, alignment: .leading)
  }
}
