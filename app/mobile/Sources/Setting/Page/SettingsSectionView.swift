import SwiftUI

struct SettingsSectionView: View {
  let section: SettingsSection
  let say: Message.Say
  @Environment(Look.self) private var look

  var body: some View {
    Section {
      rows
      if section.loading { ProgressView().frame(maxWidth: .infinity) }
    } header: {
      SettingsHeader(section: section, say: say)
    } footer: {
      section.detail.map { Text($0).crowbarUI(.footnote).foregroundStyle(look.quiet) }
    }
  }

  private var rows: some View {
    ForEach(section.rows) { row in
      SettingsRowView(row: row, columns: section.columns, say: say)
        .accessibilityActions { RowMoves(section: section, row: row, say: say) }
        .moveDisabled(!section.hasGrips)
    }
    .onMove { section.move($0, to: $1).map(say) }
  }
}
