use gpui::Context;
use sidebar::{RowId, ScopeSync};

use crate::page::place::Place;
use crate::view::View;
use crate::view::event::Event;
use crate::view::spot::Spot;

impl View {
    pub(crate) fn standing_in(&self) -> Option<&RowId> {
        self.standing_at(self.stand.level)
    }

    pub(crate) fn standing_at(
        &self,
        level: u16,
    ) -> Option<&RowId> {
        self.path.get(usize::from(level).checked_sub(1)?)
    }

    pub(crate) fn spot(
        &self,
        level: u16,
    ) -> Option<Spot> {
        let space = self.shelf.active()?.id.clone();
        let Some(above) = usize::from(level).checked_sub(1) else {
            let place = Place::Home;
            return Some(Spot { space, place });
        };
        let place = Place::Inside(self.path.get(above)?.clone());
        Some(Spot { space, place })
    }

    pub(super) fn leave_for_home(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.path.clear();
        if self.stand.level > 0 {
            cx.emit(Event::OpenLevel { level: 0 });
        }
    }

    pub(super) fn follow_path(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tree) = self.active_tree() else {
            return;
        };
        let is_there = |id: &RowId| tree.rows.iter().any(|row| &row.id == id);
        let held = self.path.iter().take_while(|id| is_there(id)).count();
        if tree.sync == ScopeSync::Pending || held == self.path.len() {
            return;
        }
        self.path.truncate(held);
        let level = u16::try_from(held).unwrap_or(u16::MAX);
        if level < self.stand.level {
            cx.emit(Event::OpenLevel { level });
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_whose_folder_is_gone_is_left(cx: &mut TestAppContext) {
        for gone in ["later", "main"] {
            let mut screen = Screen::at_home(cx);
            screen.press("row home crowbar");
            screen.press(&format!("row home {gone}"));
            let rows = home().into_iter().filter(|row| row.id.as_str() != gone);
            let rows: Vec<_> = rows.collect();
            screen.shell.put("home", &rows);
            screen.refresh();
            assert_eq!(screen.last(), Some(Event::OpenLevel { level: 1 }), "{gone}");
            screen.follow_level();
            assert_eq!(screen.element("title").label, "crowbar", "{gone}");
        }
    }

    #[gpui::test]
    fn a_page_stays_while_its_space_is_read_again(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home crowbar");
        screen.shell.reads(ScopeSync::Pending, &[]);
        screen.told.borrow_mut().clear();
        screen.refresh();
        assert_eq!(screen.last(), None);
    }
}
