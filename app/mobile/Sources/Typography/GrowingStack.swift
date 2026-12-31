import SwiftUI

struct GrowingStack<Content: View>: View {
  var alignment = HorizontalAlignment.center
  let spacing: CGFloat
  @ViewBuilder let content: Content
  @Environment(\.dynamicTypeSize) private var textSize

  var body: some View {
    layout { content }
  }

  private var layout: AnyLayout {
    textSize.isAccessibilitySize
      ? AnyLayout(VStackLayout(alignment: alignment, spacing: spacing))
      : AnyLayout(HStackLayout(spacing: spacing))
  }
}
