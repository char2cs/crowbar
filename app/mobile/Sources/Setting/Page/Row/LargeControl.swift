import SwiftUI

struct LargeControl: View {
  let named: NamedControl
  let row: SettingsRow
  let say: Message.Say

  var body: some View {
    HStack(spacing: Spacing.small) {
      if named.name != nil { words }
      RowControl(control: named.control, row: row, say: say)
    }
  }

  private var words: some View {
    Text(named.name ?? "")
      .frame(maxWidth: .infinity, alignment: .leading)
      .accessibilityHidden(true)
  }
}
