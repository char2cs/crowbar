mod called_off;
mod path;
mod settling;

use std::rc::Rc;

use gpui::Context;
use sidebar::ProjectTree;
use stage::Motion as Movement;
use ui::Motion;

use crate::view::View;
use crate::view::stand::Stand;

impl View {
    pub fn refresh(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let was = self.shelf.active().map(|space| space.id.clone());
        let waited = self.waiting();
        self.shelf.refresh();
        let is = self.shelf.active().map(|space| space.id.clone());
        if was != is {
            self.drop_carried(cx);
        }
        if self.is_path_elsewhere() {
            self.leave_for_home(cx);
        }
        self.follow_shelf(cx);
        self.return_called_off(waited, cx);
    }

    fn follow_shelf(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.settle_space(cx);
        self.follow_threads(cx);
        self.follow_removals();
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

    fn follow_removals(&mut self) {
        if self.tree.removals().tray().is_empty() {
            return;
        }
        if let Some(rows) = self.shelf.every_row() {
            self.tree.reconcile(&rows);
        }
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
}

pub(crate) fn movement(cx: &gpui::App) -> Movement {
    let still = Motion::of(cx).is_reduced().then_some(Movement::Reduced);
    still.unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::{RowId, ScopeSync};

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_space_that_appears_is_no_other_space(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let spaces = screen.shell.spaces.take();
        screen.shell.sync.replace(ScopeSync::Pending);
        screen.refresh();
        screen.stand_at(1);
        let path = vec![RowId::from("crowbar")];
        screen.view.update(screen.cx, |view, cx| {
            view.open_path(("home".into(), path.clone()), cx);
        });
        screen.shell.spaces.replace(spaces);
        screen.told.borrow_mut().clear();
        screen.refresh();
        assert_eq!(screen.last(), None);
        let found = screen
            .view
            .read_with(screen.cx, |view, _| Some(view.path()?.1.to_vec()));
        assert_eq!(found, Some(path));
    }
}
