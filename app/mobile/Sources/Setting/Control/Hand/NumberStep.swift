import SwiftUI

struct NumberStep: View {
  let icon: Symbol
  let label: String
  let message: Message?
  let say: Message.Say

  var body: some View {
    SymbolButton(symbol: icon, side: SymbolSize.small) { message.map(say) }
      .buttonRepeatBehavior(.enabled)
      .disabled(message == nil)
      .accessibilityLabel(label)
  }
}
