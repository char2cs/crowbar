import SwiftUI

struct LargeRow<Label: View>: View {
  let row: SettingsRow
  let columns: [String]
  let say: Message.Say
  @ViewBuilder let label: Label

  var body: some View {
    HStack(spacing: RowMetrics.gap) {
      words
      beside
    }
  }

  private var words: some View {
    VStack(alignment: .leading, spacing: Spacing.small) {
      label
      below
    }
  }

  private var below: some View {
    ForEach(Array(row.below(columns).enumerated()), id: \.offset) { _, named in
      LargeControl(named: named, row: row, say: say)
    }
  }

  private var beside: some View {
    ForEach(Array(row.beside.enumerated()), id: \.offset) { _, control in
      RowControl(control: control, row: row, say: say)
    }
  }
}
