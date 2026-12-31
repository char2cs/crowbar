import SwiftUI

struct SheetTitle: View {
  private static let size: CGFloat = 24

  let title: String

  var body: some View {
    Text(title)
      .crowbarHeading(size: Self.size, relativeTo: .title3)
      .lineLimit(1)
      .minimumScaleFactor(Metric.labelShrink)
      .accessibilityAddTraits(.isHeader)
  }
}
