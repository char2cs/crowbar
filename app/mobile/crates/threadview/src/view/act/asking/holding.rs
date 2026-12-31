use gpui::{Pixels, Point};
use sheet::HeldRow;
use sidebar::{Command, Intent, MenuContext, MenuEntry, Row, row_menu, space_menu};

use crate::ask::menu::groups;
use crate::look::sight::frame_of;
use crate::look::thing::Thing;
use crate::view::View;

const THEME: &str = "Edit Theme…";
const ROW_CORNER: f32 = 15.0;
const SPACE_CORNER: f32 = 14.0;

impl View {
    pub fn row_at(
        &mut self,
        at: Point<Pixels>,
    ) -> Option<HeldRow> {
        let sight = self.sights.under(at)?;
        let entries = self.entries_of(&sight.thing)?;
        let corner = match &sight.thing {
            Thing::Space(_) => SPACE_CORNER,
            _ => ROW_CORNER,
        };
        Some(HeldRow {
            id: sight.part.id.into(),
            frame: frame_of(sight.part.frame),
            corner,
            groups: groups(&entries),
            movable: self.is_movable(&sight.thing),
        })
    }

    pub(crate) fn entries_of(
        &mut self,
        thing: &Thing,
    ) -> Option<Vec<MenuEntry>> {
        if let Thing::Space(space) | Thing::FoundSpace(space) = thing {
            let theme = MenuEntry::action(THEME, Intent::Send(Command::EditTheme));
            let more = space_menu(&**self.shelf.data(), space);
            return Some([theme].into_iter().chain(more).collect());
        }
        let row = self.row_of(thing)?;
        let context = MenuContext::of(&**self.shelf.data(), &row.id);
        Some(row_menu(&row, &context))
    }

    pub(crate) fn row_of(
        &mut self,
        thing: &Thing,
    ) -> Option<Row> {
        let (Thing::Row(space, row) | Thing::Working(space, row) | Thing::Found(space, row)) =
            thing
        else {
            return None;
        };
        self.shelf
            .row(space, row)
            .filter(|row| !self.is_leaving(&row.id))
    }

    fn is_movable(
        &mut self,
        thing: &Thing,
    ) -> bool {
        let is_in_the_list = matches!(thing, Thing::Row(..));
        let row = self.row_of(thing);
        let is_live = row.is_some_and(|row| !row.greyed && !row.draws_as_operation());
        is_in_the_list && is_live
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use gpui::{point, px};

    use super::*;
    use crate::test_support::rows::{home, working};
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_held_row_has_its_menu_and_only_a_row_of_the_list_can_be_carried(cx: &mut TestAppContext) {
        const CASES: [(&str, bool, f32); 3] = [
            ("row home dark", true, ROW_CORNER),
            ("working home drafts", false, ROW_CORNER),
            ("space home", false, SPACE_CORNER),
        ];
        let mut screen = Screen::at_home(cx);
        screen.shell.put("home", &{
            let mut rows = working(home(), &["drafts"]);
            rows.iter_mut()
                .filter(|row| row.id.as_str() == "dark")
                .for_each(|row| row.depth = 0);
            rows.rotate_left(6);
            rows
        });
        screen.refresh();
        screen.wait(std::time::Duration::from_secs(1));
        for (id, movable, corner) in CASES {
            let at = screen.part_of(id, 0.5);
            let held = screen.view.update(screen.cx, |view, _| view.row_at(at));
            let held = held.expect("it can be held");
            assert_eq!((held.id.as_str(), held.movable), (id, movable));
            assert!((held.corner - corner).abs() < f32::EPSILON, "{id}");
            assert!(!held.groups.is_empty(), "{id}");
        }
    }

    #[gpui::test]
    fn where_nothing_is_nothing_is_held(cx: &mut TestAppContext) {
        let screen = Screen::at_home(cx);
        let away = point(px(200.0), px(600.0));
        let held = screen.view.update(screen.cx, |view, _| view.row_at(away));
        assert_eq!(held, None);
    }
}
