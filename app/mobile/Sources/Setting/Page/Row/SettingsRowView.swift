import SwiftUI

struct SettingsRowView: View {
  static let column: CGFloat = 58

  let row: SettingsRow
  let columns: [String]
  let say: Message.Say
  @Environment(Look.self) private var look
  @Environment(\.dynamicTypeSize) private var textSize

  var body: some View {
    RowPress(place: row.whole, say: say) { content }
      .contextMenu { MenuGroups(groups: row.menu, menu: row.id, say: say) }
      .accessibilityElement(children: .contain)
      .accessibilityIdentifier(row.id)
  }

  @ViewBuilder private var content: some View {
    if textSize.isAccessibilitySize {
      LargeRow(row: row, columns: columns, say: say) { pressed }
    }
    if !textSize.isAccessibilitySize { usual }
  }

  private var usual: some View {
    layout {
      pressed
      controls
    }
  }

  private var pressed: some View {
    RowPress(place: row.label, say: say) { label }
  }

  private var label: some View {
    PartLabel(
      title: row.title,
      detail: row.detail,
      icon: row.icon,
      tone: row.tone.color(look)
    )
  }

  private var layout: AnyLayout {
    row.isWide
      ? AnyLayout(VStackLayout(alignment: .leading, spacing: Spacing.small))
      : AnyLayout(HStackLayout(spacing: RowMetrics.gap))
  }

  private var controls: some View {
    HStack(spacing: Spacing.small) { hands }
  }

  private var hands: some View {
    ForEach(Array(row.controls.enumerated()), id: \.offset) { _, control in
      RowControl(control: control, row: row, say: say)
        .frame(width: columns.count > 1 ? Self.column : nil)
    }
  }
}
