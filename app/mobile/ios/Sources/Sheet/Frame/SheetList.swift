import SwiftUI

struct SheetList<Rows: View>: View {
  let title: String
  let close: (() -> Void)?
  @ViewBuilder let rows: Rows
  @Environment(Look.self) private var look

  var body: some View {
    List {
      rows.listRowBackground(look.raised)
    }
    .listStyle(.insetGrouped)
    .scrollContentBackground(.hidden)
    .background(look.surface.ignoresSafeArea())
    .crowbarUI()
    .modifier(SheetTop(title: title, close: close))
  }
}
