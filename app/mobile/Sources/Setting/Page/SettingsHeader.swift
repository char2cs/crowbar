import SwiftUI

struct SettingsHeader: View {
  let section: SettingsSection
  let say: Message.Say
  @Environment(Look.self) private var look
  @Environment(\.dynamicTypeSize) private var textSize

  var body: some View {
    GrowingStack(alignment: .leading, spacing: Spacing.small) {
      heading
      section.chooser.map { ControlView(control: $0, say: say).textCase(nil) }
    }
    .padding(.trailing, section.hasGrips ? RowMetrics.grip : 0)
  }

  private var heading: some View {
    HStack(alignment: .firstTextBaseline, spacing: Spacing.small) {
      section.title.map { SheetHeading(title: $0) }
      Spacer(minLength: 0)
      if !textSize.isAccessibilitySize { columns }
    }
    .accessibilityElement(children: .combine)
  }

  private var columns: some View {
    ForEach(section.columns, id: \.self) { column in
      Text(column)
        .crowbarUI(.caption)
        .foregroundStyle(look.quiet)
        .textCase(nil)
        .frame(width: SettingsRowView.column)
    }
  }
}
