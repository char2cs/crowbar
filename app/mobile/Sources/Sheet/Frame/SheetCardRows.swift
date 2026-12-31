import SwiftUI

struct SheetCardRows: View {
  let rows: SubviewsCollection

  var body: some View {
    ForEach(rows) { row in
      if row.id != rows.first?.id { Divider() }
      row.padding(.vertical, Spacing.tight)
    }
  }
}
