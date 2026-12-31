import SwiftUI

struct RowControl: View {
  let control: SettingsControl
  let row: SettingsRow
  let say: Message.Say

  private var place: String? { row.isSplit ? control.opens : nil }

  var body: some View {
    RowPress(place: place, say: say) { ControlView(control: control, say: say) }
      .accessibilityHidden(place != nil)
  }
}
