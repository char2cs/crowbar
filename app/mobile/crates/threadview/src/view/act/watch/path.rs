use gpui::Context;
use sidebar::{RowId, ScopeSync};

use crate::page::place::Place;
use crate::view::View;
use crate::view::event::Event;
use crate::view::spot::Spot;

impl View {
    #[must_use]
    pub fn path(&self) -> &[RowId] {
        &self.path
    }

    pub fn restore(
        &mut self,
        path: Vec<RowId>,
        cx: &mut Context<'_, Self>,
    ) {
        self.drop_carried(cx);
        self.path = path;
        self.shelf.refresh();
        self.follow_shelf(cx);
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

    pub(super) fn leave_for_home(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.drop_carried(cx);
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
        self.tree.reconcile(tree.rows.iter().map(|row| &row.id));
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

    type Case = (&'static [&'static str], ScopeSync, &'static [&'static str]);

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

    #[gpui::test]
    fn a_path_that_was_kept_is_walked_again_as_far_as_it_leads(cx: &mut TestAppContext) {
        const CASES: [Case; 3] = [
            (
                &["crowbar", "later"],
                ScopeSync::Ready,
                &["crowbar", "later"],
            ),
            (&["crowbar", "gone"], ScopeSync::Ready, &["crowbar"]),
            (
                &["crowbar", "gone"],
                ScopeSync::Pending,
                &["crowbar", "gone"],
            ),
        ];
        for (kept, sync, walked) in CASES {
            let mut screen = Screen::at_home(cx);
            screen.stand_at(2);
            screen.shell.reads(sync, &home());
            let path = |ids: &[&str]| ids.iter().map(|id| RowId::from(*id)).collect::<Vec<_>>();
            screen
                .view
                .update(screen.cx, |view, cx| view.restore(path(kept), cx));
            let found = screen
                .view
                .read_with(screen.cx, |view, _| view.path().to_vec());
            assert_eq!(found, path(walked));
            let is_shorter = kept.len() > walked.len();
            assert_eq!(screen.last().is_some(), is_shorter, "{kept:?}");
        }
    }
}
