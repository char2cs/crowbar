import SwiftUI

struct ChoiceRows: View {
  let choices: [Choice]
  let chosen: String?
  let choose: (String) -> Void

  var body: some View {
    ForEach(choices) { choice in
      ChoiceRow(choice: choice, isChosen: choice.id == chosen) { choose(choice.id) }
    }
  }
}
