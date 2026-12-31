import SwiftUI

struct SettingsView: View {
  let settings: SettingsContent
  let model: SheetModel
  @State private var left: Set<String> = []

  private var shown: SettingsContent { settings.without(left) }

  var body: some View {
    NavigationStack(path: path) {
      page(settings.pages.first)
        .navigationDestination(for: String.self) { page(settings.page($0)) }
    }
    .onChange(of: settings.pages.map(\.id)) { left = [] }
  }

  private var page: (SettingsPage?) -> SettingsPageView? {
    { page in
      let isFirst = page?.id == settings.pages.first?.id
      let close = isFirst ? model.close : nil
      return page.map { SettingsPageView(page: $0, say: model.say, close: close) }
    }
  }

  private var path: Binding<[String]> {
    Binding(get: { shown.pages.dropFirst().map(\.id) }, set: { leave(shown.gone(from: $0)) })
  }

  private var leave: ([String]) -> Void {
    { pages in
      left.formUnion(pages)
      for page in pages { model.leave(page) }
    }
  }
}
