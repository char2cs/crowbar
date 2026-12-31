use gpui::Context;
use ui::Motion;

use crate::look::along::along;
use crate::view::View;
use crate::view::act::watch::movement;

impl View {
    pub(super) fn settle_space(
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

    pub(crate) fn follow_threads(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let shelf = &mut self.shelf;
        let tray = self.tree.removals().tray();
        self.rosters
            .retain(|space, _| shelf.spaces().iter().any(|one| &one.id == space));
        for (space, roster) in &mut self.rosters {
            roster.follow((&shelf.tree(space).rows, tray), now, motion);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_space_that_was_chosen_elsewhere_slides_in(cx: &mut TestAppContext) {
        let mut screen = Screen::open(
            cx,
            Shell::new(vec![
                (project("here", "home"), home()),
                (project("here", "work"), home()),
            ]),
        );
        let other = screen.shell.spaces.borrow()[1].0.id.clone();
        let is_moving = |screen: &mut Screen<'_>| screen.view.read_with(screen.cx, View::is_moving);
        assert!(!is_moving(&mut screen));
        let host = screen.shell.shown.borrow().clone();
        screen.shell.active.borrow_mut().insert(host, other);
        screen.refresh();
        assert!(is_moving(&mut screen));
    }
}
