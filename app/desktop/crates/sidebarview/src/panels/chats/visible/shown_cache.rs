mod closing;
mod shown_key;
mod shown_rows;

pub(crate) use closing::Closing;
pub(crate) use shown_rows::ShownRows;

use std::collections::HashMap;
use std::rc::Rc;

use sidebar::ProjectId;

use crate::sidebar::Sidebar;
use shown_key::ShownKey;

#[derive(Default)]
pub(crate) struct ShownCache(HashMap<ProjectId, Rc<ShownRows>>);

impl Sidebar {
    pub(crate) fn shown_rows(
        &mut self,
        project: &ProjectId,
        closing: Closing,
    ) -> Option<Rc<ShownRows>> {
        let listed = self.listed();
        let space = listed
            .iter()
            .position(|(listed, _)| &listed.id == project)?;
        let key = ShownKey {
            listed,
            shape: self.tree.shape(),
            closing,
        };
        if let Some(kept) = self
            .lists
            .shown
            .0
            .get(project)
            .filter(|kept| kept.key.matches(&key))
        {
            return Some(Rc::clone(kept));
        }
        let built = Rc::new(self.build_rows(key, space)?);
        self.lists
            .shown
            .0
            .retain(|_, kept| Rc::ptr_eq(&kept.key.listed, &built.key.listed));
        self.lists
            .shown
            .0
            .insert(project.clone(), Rc::clone(&built));
        Some(built)
    }

    fn build_rows(
        &self,
        key: ShownKey,
        space: usize,
    ) -> Option<ShownRows> {
        let rows = &key.listed.get(space)?.1.rows;
        let drawn = self.tree.drawn(rows, &key.closing.rows);
        let rows = drawn.as_ref().unwrap_or(rows);
        let shown = self.tree.shown(rows, &key.closing.folds);
        Some(ShownRows {
            key,
            space,
            drawn,
            shown,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    fn shown_now(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Rc<ShownRows> {
        sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("an active space");
            this.shown_rows(&project, Closing::default())
                .expect("its rows")
        })
    }

    fn drawn(
        sidebar: &gpui::Entity<Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> (usize, usize) {
        let shown = shown_now(sidebar, cx);
        (shown.shown.len(), shown.rows().len())
    }

    #[gpui::test]
    fn a_redraw_filters_the_tree_only_after_a_shape_change(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let first = shown_now(&sidebar, cx);
        for _ in 0..3 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert!(Rc::ptr_eq(&first, &shown_now(&sidebar, cx)), "a redraw");
        sidebar.update(cx, |this, _| this.tree.toggle_fold(&RowId::from("demo")));
        let folded = shown_now(&sidebar, cx);
        assert!(!Rc::ptr_eq(&first, &folded), "a fold");
        assert!(folded.shown.len() < first.shown.len());
        assert!(Rc::ptr_eq(&folded, &shown_now(&sidebar, cx)), "and again");
    }

    #[gpui::test]
    fn every_visible_row_is_drawn(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (shown, listed) = drawn(&sidebar, cx);
        assert!(shown > 0 && shown <= listed);
    }

    #[gpui::test]
    fn folding_a_parent_draws_fewer_rows(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (before, _) = drawn(&sidebar, cx);
        sidebar.update(cx, |this, _| this.tree.toggle_fold(&RowId::from("demo")));
        assert!(drawn(&sidebar, cx).0 < before);
    }
}
