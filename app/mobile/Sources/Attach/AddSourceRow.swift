import SwiftUI

struct AddSourceRow: View {
  let source: AddSource
  let pick: (AddSource) -> Void

  var body: some View {
    Button(action: choose) {
      PartLabel(title: source.title, detail: nil, icon: source.icon)
        .frame(minHeight: Metric.tapTarget)
        .contentShape(.rect)
    }
    .buttonStyle(.plain)
    .accessibilityIdentifier(source.id)
  }

  private var choose: () -> Void { { pick(source) } }
}
