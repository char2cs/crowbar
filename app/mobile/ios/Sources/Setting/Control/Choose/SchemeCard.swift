import SwiftUI

struct SchemeCard: View {
  private static let corner: CGFloat = 14

  let scheme: Scheme
  let isChosen: Bool
  let choose: () -> Void
  @Environment(Look.self) private var look

  var body: some View {
    Button(action: choose) { card }
      .buttonStyle(.plain)
      .accessibilityLabel(scheme.title)
      .accessibilityAddTraits(isChosen ? .isSelected : [])
  }

  private var card: some View {
    VStack(spacing: Spacing.small) {
      SchemeFace(scheme: scheme)
        .frame(height: Metric.previewHeight)
        .clipShape(.rect(cornerRadius: Self.corner))
        .overlay { border }
      Text(scheme.title)
        .crowbarUI(.footnote, weight: isChosen ? .medium : .regular)
        .foregroundStyle(isChosen ? look.text : look.quiet)
    }
    .contentShape(.rect)
  }

  private var border: some View {
    RoundedRectangle(cornerRadius: Self.corner)
      .strokeBorder(look.accent, lineWidth: isChosen ? Metric.selectedBorder : 0)
  }
}
