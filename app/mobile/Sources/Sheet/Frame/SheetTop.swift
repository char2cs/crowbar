import SwiftUI

struct SheetTop: ViewModifier {
  private static let titleSize: CGFloat = 24

  let title: String
  let close: (() -> Void)?

  func body(content: Content) -> some View {
    content
      .navigationTitle(title)
      .navigationBarTitleDisplayMode(.inline)
      .toolbarBackgroundVisibility(.hidden, for: .navigationBar)
      .toolbar { items }
  }

  @ToolbarContentBuilder private var items: some ToolbarContent {
    ToolbarItem(placement: .principal) { heading }
    if let close { ToolbarItem(placement: .cancellationAction) { CloseButton(close: close) } }
  }

  private var heading: some View {
    Text(title)
      .crowbarHeading(size: Self.titleSize, relativeTo: .title3)
      .lineLimit(1)
      .minimumScaleFactor(Metric.labelShrink)
      .accessibilityAddTraits(.isHeader)
  }
}
