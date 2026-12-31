import SwiftUI

struct SheetHeading: View {
  private static let size: CGFloat = 17

  let title: String
  @Environment(Look.self) private var look

  var body: some View {
    Text(title)
      .crowbarHeading(size: Self.size, relativeTo: .subheadline)
      .foregroundStyle(look.quiet)
      .textCase(nil)
      .accessibilityAddTraits(.isHeader)
  }
}
