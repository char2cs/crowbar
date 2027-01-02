import SwiftUI

struct SheetTop: ViewModifier {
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
    ToolbarItem(placement: .principal) { SheetTitle(title: title) }
    if let close {
      ToolbarItem(placement: .cancellationAction) { CloseButton(close: close) }
        .sharedBackgroundVisibility(.hidden)
    }
  }
}
