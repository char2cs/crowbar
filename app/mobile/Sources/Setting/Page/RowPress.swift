import SwiftUI

struct RowPress<Label: View>: View {
  let place: String?
  let say: Message.Say
  @ViewBuilder let label: Label

  var body: some View {
    switch place {
    case .some: button
    case .none: label
    }
  }

  private var button: some View {
    Button {
      if let place { say(.press(id: place)) }
    } label: {
      label.frame(minHeight: Metric.tapTarget).contentShape(.rect)
    }
    .buttonStyle(.plain)
  }
}
