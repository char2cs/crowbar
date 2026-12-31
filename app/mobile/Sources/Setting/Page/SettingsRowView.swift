import SwiftUI

struct SettingsRowView: View {
  static let column: CGFloat = 58

  let row: SettingsRow
  let columns: Int
  let say: Message.Say
  @Environment(Look.self) private var look
  @Environment(\.dynamicTypeSize) private var textSize

  var body: some View {
    RowPress(place: row.whole, say: say) { content }
      .contextMenu { MenuGroups(groups: row.menu, menu: row.id, say: say) }
      .accessibilityElement(children: .contain)
      .accessibilityIdentifier(row.id)
  }

  private var content: some View {
    layout {
      RowPress(place: row.label, say: say) { label }
      controls
    }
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
    textSize.isAccessibilitySize || row.isWide
      ? AnyLayout(VStackLayout(alignment: .leading, spacing: Spacing.small))
      : AnyLayout(HStackLayout(spacing: RowMetrics.gap))
  }

  private var controls: some View {
    HStack(spacing: Spacing.small) { hands }
  }

  private var hands: some View {
    ForEach(Array(row.controls.enumerated()), id: \.offset) { _, control in
      RowControl(control: control, row: row, say: say).frame(width: width)
    }
  }

  private var width: CGFloat? {
    columns > 1 && !textSize.isAccessibilitySize ? Self.column : nil
  }
}
