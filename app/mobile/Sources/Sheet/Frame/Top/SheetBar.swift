import SwiftUI

struct SheetBar: View {
  let title: String
  let close: () -> Void

  var body: some View {
    HStack(spacing: Spacing.small) {
      CloseButton(close: close)
        .frame(width: Metric.tapTarget, height: Metric.tapTarget)
        .glassEffect(.regular.interactive(), in: .circle)
      SheetTitle(title: title).frame(maxWidth: .infinity)
      Color.clear.frame(width: Metric.tapTarget, height: Metric.tapTarget)
    }
    .padding(Spacing.large)
  }
}
