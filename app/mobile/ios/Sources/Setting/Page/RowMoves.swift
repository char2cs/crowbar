import SwiftUI

struct RowMoves: View {
  let section: SettingsSection
  let row: SettingsRow
  let say: Message.Say

  var body: some View {
    if let message = section.step(row, by: -1) { Button("Move up") { say(message) } }
    if let message = section.step(row, by: 1) { Button("Move down") { say(message) } }
  }
}
