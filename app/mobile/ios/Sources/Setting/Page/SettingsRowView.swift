import SwiftUI

struct SettingsRowView: View {
  static let column: CGFloat = 58

  let row: SettingsRow
  let columns: Int
  let say: Message.Say
  @Environment(Look.self) private var look
  @Environment(\.dynamicTypeSize) private var textSize

  var body: some View {
    pressable
      .contextMenu { MenuGroups(groups: row.menu, menu: row.id, say: say) }
      .accessibilityElement(children: .contain)
      .accessibilityIdentifier(row.id)
  }

  @ViewBuilder private var pressable: some View {
    switch row.opens {
    case .some(let place):
      Button {
        say(.press(id: place))
      } label: {
        content.contentShape(.rect)
      }
      .buttonStyle(.plain)
    case .none:
      content
    }
  }

  private var content: some View {
    layout {
      PartLabel(
        title: row.title,
        detail: row.detail,
        icon: row.icon,
        tone: row.tone.color(look)
      )
      controls
    }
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
      ControlView(control: control, say: say).frame(width: width)
    }
  }

  private var width: CGFloat? {
    columns > 1 && !textSize.isAccessibilitySize ? Self.column : nil
  }
}
