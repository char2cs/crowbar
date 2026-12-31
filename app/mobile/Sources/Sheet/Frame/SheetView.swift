import SwiftUI

struct SheetView: View {
  let model: SheetModel
  let art: SheetArt

  var body: some View {
    page
      .environment(art.look)
      .environment(art.symbols)
      .environment(model.pen)
      .environment(model.room)
      .tint(art.look.accent)
      .foregroundStyle(art.look.text)
  }

  @ViewBuilder private var page: some View {
    switch model.content {
    case .models(let models):
      ModelsView(models: models, say: model.say, close: model.close)
    case .add(let add):
      AddView(add: add, say: model.say, pick: model.pick, close: model.close)
    case .settings(let settings):
      SettingsView(settings: settings, say: model.say, close: model.close)
    case .theme(let theme):
      ThemeView(theme: theme, say: model.say, close: model.close)
    case .places(let places):
      PlacesView(places: places, say: model.say, close: model.close)
    }
  }
}
