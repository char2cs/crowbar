use gpui::{Context, Pixels, Point, Window};
use sidebar::{MenuContext, ProjectTree, Row, RowId};

use crate::panels::row_menu;
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(super) fn open_row_menu(
        &mut self,
        (id, at): (&RowId, Point<Pixels>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((_, row)) = self.listed_row_anywhere(id) else {
            return;
        };
        let entries = row_menu(&row, &self.menu_context(id));
        Self::pop_menu((entries, at), window, cx);
    }

    pub(in crate::sidebar) fn listed_row_anywhere(
        &mut self,
        id: &RowId,
    ) -> Option<(ProjectTree, Row)> {
        let spaces = self.listed();
        spaces.iter().find_map(|(_, tree)| {
            let row = tree.rows.iter().find(|row| &row.id == id)?;
            Some((tree.clone(), row.clone()))
        })
    }

    fn menu_context(
        &self,
        row: &RowId,
    ) -> MenuContext {
        MenuContext {
            targets: self.data.move_targets(row),
            running: self
                .data
                .running_agents()
                .into_iter()
                .find(|agent| &agent.row == row)
                .map(|agent| agent.title),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px};
    use sidebar::{Intent, RowKind};

    use super::*;
    use crate::sidebar::row::RowAction;
    use crate::test_support::answer_menus_with;
    use crate::test_support::prelude::*;

    const CASES: [(&str, &[f32]); 2] = [("chat", &[40.0]), ("gone", &[])];

    fn asked_at(
        cx: &mut TestAppContext,
        row: &str,
    ) -> Vec<Point<Pixels>> {
        let popped = answer_menus_with(cx, None);
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let action = RowAction::Menu {
            row: RowId::from(row),
            at: point(px(40.0), px(200.0)),
        };
        sidebar.update_in(cx, |this, window, cx| this.act(action, window, cx));
        let asked = popped.borrow();
        asked.iter().map(|request| request.at).collect()
    }

    #[gpui::test]
    fn a_row_menu_opens_at_the_pointer_only_for_a_listed_row(cx: &mut TestAppContext) {
        for (row, opened) in CASES {
            let wanted: Vec<_> = opened.iter().map(|x| point(px(*x), px(200.0))).collect();
            assert_eq!(asked_at(&mut *cx, row), wanted, "{row}");
        }
    }

    fn is_held(
        sidebar: &Sidebar,
        row: &RowId,
    ) -> bool {
        sidebar.tree.removals().tray().get(row).is_some()
    }

    #[gpui::test]
    fn a_row_of_another_space_answers_its_menu_and_can_be_removed(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.fill("website", vec![Row::new("far", RowKind::Chat, 0, "Far")]);
        let far = RowId::from("far");
        let menu = RowAction::Menu {
            row: far.clone(),
            at: point(px(0.0), px(0.0)),
        };
        sidebar.update_in(cx, |this, window, cx| {
            this.data_changed(cx);
            this.act(menu, window, cx);
            this.apply(Intent::RequestRemoval(far.clone()), window, cx);
        });
        assert!(!popped.borrow().is_empty(), "its menu");
        let held = sidebar.read_with(cx, |this, _| is_held(this, &far));
        assert!(held, "held for removal");
    }
}
