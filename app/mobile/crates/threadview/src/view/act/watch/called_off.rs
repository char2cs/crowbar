use gpui::Context;
use sidebar::{Row, RowId};

use crate::view::View;
use crate::view::act::hand::refused::standing;
use crate::view::carry::parting::{Parting, Standing};
use crate::view::carry::room::Room;

impl View {
    pub(super) fn waiting(&mut self) -> Vec<Parting> {
        let Some(space) = self.shelf.active().map(|space| space.id.clone()) else {
            return Vec::new();
        };
        let tree = self.shelf.tree(&space);
        let waits = tree.rows.iter().filter(|row| row.pending_move.is_some());
        let parted = waits.map(|row| {
            let heights = self.heights_of(&row.id);
            let mut parting = Parting::new(space.clone(), row.id.clone(), heights);
            parting.from = standing(&tree.rows, &row.id);
            parting.to = parting.from.1.clone().map(Room::After);
            parting.returns = true;
            parting
        });
        parted.collect()
    }

    pub(super) fn return_called_off(
        &mut self,
        waited: Vec<Parting>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tree) = self.active_tree() else {
            return;
        };
        let left = |parting: &Parting| is_called_off(&tree.rows, (&parting.row, &parting.from));
        let Some(parting) = waited.into_iter().find(left) else {
            return;
        };
        self.dropped = Some(parting);
        if self.landing.is_none() {
            self.turn_around(cx);
        }
    }
}

fn is_called_off(
    rows: &[Row],
    (id, stood): (&RowId, &Standing),
) -> bool {
    let row = rows.iter().find(|row| &row.id == id);
    row.is_some_and(|row| row.pending_move.is_none()) && &standing(rows, id) != stood
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};

    use crate::test_support::rows::{home, thread};
    use crate::test_support::screen::Screen;

    const SETTLE: Duration = Duration::from_millis(400);

    fn waiting() -> Vec<sidebar::Row> {
        let mut rows = home();
        rows.retain(|row| row.id.as_str() != "locks");
        let mut row = thread("locks", 0, "Lock files");
        row.pending_move = Some("Ideas".to_owned());
        rows.insert(rows.len() - 3, row);
        rows
    }

    fn height_after(
        screen: &mut Screen<'_>,
        rows: &[sidebar::Row],
    ) -> gpui::Pixels {
        screen.shell.put("home", rows);
        screen.refresh();
        screen.wait(Duration::from_millis(60));
        screen.element("row home locks").frame.size.height
    }

    #[gpui::test]
    fn a_move_that_is_called_off_brings_the_row_back_while_its_place_opens(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::at_home(cx);
        screen.shell.put("home", &waiting());
        screen.refresh();
        screen.draw();
        let coming = height_after(&mut screen, &home());
        assert!(coming > px(0.0) && coming < px(50.0), "{coming:?}");
        screen.wait(SETTLE);
        assert_eq!(screen.element("row home locks").frame.size.height, px(50.0));
        assert!(screen.told.borrow().is_empty(), "nothing went wrong");
    }

    #[gpui::test]
    fn a_move_that_is_done_moves_nothing(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.shell.put("home", &waiting());
        screen.refresh();
        screen.draw();
        let mut done = waiting();
        for row in &mut done {
            row.pending_move = None;
        }
        assert_eq!(height_after(&mut screen, &done), px(50.0));
    }
}
