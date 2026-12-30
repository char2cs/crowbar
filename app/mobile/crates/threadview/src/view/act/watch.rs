use std::rc::Rc;

use gpui::Context;
use sidebar::{ProjectTree, RowId, ScopeSync};
use stage::Motion as Movement;
use ui::Motion;

use crate::look::along::along;
use crate::page::place::Place;
use crate::view::View;
use crate::view::event::Event;
use crate::view::spot::Spot;
use crate::view::stand::Stand;

impl View {
    pub fn refresh(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let was = self.shelf.active().map(|space| space.id.clone());
        self.shelf.refresh();
        let is = self.shelf.active().map(|space| space.id.clone());
        if was != is {
            self.leave_for_home(cx);
        }
        self.settle_space(cx);
        self.follow_threads(cx);
        self.follow_path(cx);
        self.close_gone_dialog(cx);
        self.look_again(cx);
        self.show_folder(cx);
        self.changed(cx);
    }

    pub fn stand(
        &mut self,
        stand: Stand,
        cx: &mut Context<'_, Self>,
    ) {
        if self.stand == stand {
            return;
        }
        self.stand = stand;
        cx.notify();
    }

    fn follow_removals(
        &mut self,
        tree: &ProjectTree,
    ) {
        if self.tree.removals().tray().is_empty() {
            return self.tree.reconcile(tree.rows.iter().map(|row| &row.id));
        }
        let spaces = self.shelf.data().search_spaces();
        let rows = spaces.iter().flat_map(|space| &space.rows);
        let rows = rows.chain(&tree.rows).map(|row| &row.id);
        self.tree.reconcile(rows);
    }

    pub(crate) fn changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.pages.clear();
        cx.notify();
    }

    pub(crate) fn active_tree(&mut self) -> Option<Rc<ProjectTree>> {
        let space = self.shelf.active()?.id.clone();
        Some(self.shelf.tree(&space))
    }

    pub(crate) fn standing_in(&self) -> Option<&RowId> {
        let level = usize::from(self.stand.level);
        self.path.get(level.checked_sub(1)?)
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

    fn leave_for_home(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.drop_carried(cx);
        self.path.clear();
        if self.stand.level > 0 {
            cx.emit(Event::OpenLevel { level: 0 });
        }
    }

    fn settle_space(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let at = along(self.shelf.at());
        let is_there = (self.spaces.target() - at).abs() < f32::EPSILON;
        if is_there || self.follows.is_some() {
            return;
        }
        self.spaces.go(at, self.clock.now(), movement(cx));
    }

    fn follow_threads(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let shelf = &mut self.shelf;
        self.rosters
            .retain(|space, _| shelf.spaces().iter().any(|one| &one.id == space));
        for (space, roster) in &mut self.rosters {
            roster.follow(&shelf.tree(space).rows, now, motion);
        }
    }

    fn follow_path(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tree) = self.active_tree() else {
            return;
        };
        self.follow_removals(&tree);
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

pub(crate) fn movement(cx: &gpui::App) -> Movement {
    let still = Motion::of(cx).is_reduced().then_some(Movement::Reduced);
    still.unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_whose_folder_is_gone_is_left(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home crowbar");
        screen.press("row home later");
        let rows = home().into_iter().filter(|row| row.id.as_str() != "later");
        let rows: Vec<_> = rows.collect();
        screen.shell.put("home", &rows);
        screen.refresh();
        assert_eq!(screen.last(), Some(Event::OpenLevel { level: 1 }));
        screen.follow_level();
        assert_eq!(screen.element("title").label, "crowbar");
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
