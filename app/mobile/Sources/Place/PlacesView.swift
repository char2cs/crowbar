import SwiftUI

struct PlacesView: View {
  let places: PlacesContent
  let say: Message.Say
  let close: () -> Void

  var body: some View {
    NavigationStack {
      SheetList(title: places.title, close: close) { rows }
    }
  }

  private var rows: some View {
    Section {
      ChoiceRows(choices: places.places, chosen: places.chosen) { say(.pickPlace(place: $0)) }
    }
  }
}
