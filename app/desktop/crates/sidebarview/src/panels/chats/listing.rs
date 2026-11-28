use std::rc::Rc;

use gpui::App;
use sidebar::{Command, Error, Project, ProjectTree, Row};

use crate::sidebar::Sidebar;

pub(crate) type Listed = Rc<[(Project, ProjectTree)]>;

#[derive(Debug)]
pub(crate) enum Listing {
    Read(Listed),
    Pruned(Listed),
}

impl Listing {
    fn spaces(&self) -> Listed {
        match self {
            Self::Read(spaces) | Self::Pruned(spaces) => Rc::clone(spaces),
        }
    }
}

impl Sidebar {
    pub(crate) fn listed(&mut self) -> Listed {
        if let Some(Listing::Pruned(spaces)) = &self.listed {
            return Rc::clone(spaces);
        }
        let spaces = self.read_spaces();
        let rows = spaces.iter().flat_map(|(_, tree)| tree.rows.iter());
        let rows: Vec<Row> = rows.cloned().collect();
        self.tree.reconcile(&rows);
        self.folds.forget_gone(&rows);
        self.listed = Some(Listing::Pruned(Rc::clone(&spaces)));
        spaces
    }

    pub(crate) fn read_spaces(&mut self) -> Listed {
        if let Some(listing) = &self.listed {
            return listing.spaces();
        }
        let projects = self.data.projects().into_iter();
        let spaces: Listed = projects
            .map(|project| {
                let tree = self.data.tree(&project.id);
                (project, tree)
            })
            .collect();
        self.listed = Some(Listing::Read(Rc::clone(&spaces)));
        spaces
    }

    pub(crate) fn data_moved(
        &mut self,
        cx: &App,
    ) {
        self.listed = None;
        self.follow_space(cx);
    }

    pub(crate) fn dispatch(
        &mut self,
        command: Command,
        cx: &App,
    ) -> Result<(), Error> {
        let sent = self.sink.dispatch(command);
        self.data_moved(cx);
        sent
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn reading_the_spaces_leaves_the_folds_for_the_tree_to_prune(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let gone = RowId::from("gone");
        let kept = |this: &Sidebar| this.tree.folded().any(|row| row == &gone);
        sidebar.update(cx, |this, _| {
            this.tree.toggle_fold(&gone);
            this.listed = None;
            this.read_spaces();
            assert!(kept(this), "a read prunes nothing");
            let read = recorder.trees_read();
            this.listed();
            assert!(!kept(this), "the tree prunes what is gone");
            assert_eq!(recorder.trees_read(), read, "from the same read");
        });
    }

    #[gpui::test]
    fn rows_are_read_again_only_after_a_change(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let read = recorder.trees_read();
        for _ in 0..3 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert_eq!(recorder.trees_read(), read, "a redraw reads nothing");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert!(recorder.trees_read() > read, "a change is read");
    }
}
