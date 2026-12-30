import SwiftUI

struct StepButton: View {
  let step: ThemeStep
  let steps: [ThemeStep]
  let say: Message.Say

  var body: some View {
    SymbolButton(symbol: step.icon, side: SymbolSize.large) { say(.stepTheme(step: step)) }
      .disabled(!steps.contains(step))
      .accessibilityLabel(step.title)
      .accessibilityIdentifier(step.rawValue)
  }
}
