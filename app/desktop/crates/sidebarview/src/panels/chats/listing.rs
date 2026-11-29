use std::rc::Rc;

use gpui::App;
use sidebar::{Command, Error, HostId, Project, ProjectTree, Row};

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
        let host = self.data.shown_host();
        if let Some(Listing::Pruned(spaces)) = self.listed.get(&host) {
            return Rc::clone(spaces);
        }
        let spaces = self.read_spaces();
        let rows = spaces.iter().flat_map(|(_, tree)| tree.rows.iter());
        let rows: Vec<Row> = rows.cloned().collect();
        self.tree.reconcile(&rows);
        self.folds.forget_gone(&rows);
        self.listed
            .insert(host, Listing::Pruned(Rc::clone(&spaces)));
        spaces
    }

    pub(crate) fn read_spaces(&mut self) -> Listed {
        self.spaces_on(self.data.shown_host())
    }

    pub(crate) fn spaces_on(
        &mut self,
        host: Option<HostId>,
    ) -> Listed {
        if let Some(listing) = self.listed.get(&host) {
            return listing.spaces();
        }
        let shown = self.data.shown_host();
        let projects = match host.as_ref().filter(|&host| Some(host) != shown.as_ref()) {
            Some(other) => self.data.projects_on(other),
            None => self.data.projects(),
        };
        let spaces: Listed = projects
            .into_iter()
            .map(|project| {
                let tree = self.data.tree(&project.id);
                (project, tree)
            })
            .collect();
        self.listed.insert(host, Listing::Read(Rc::clone(&spaces)));
        spaces
    }

    pub(crate) fn data_moved(
        &mut self,
        cx: &App,
    ) {
        let revision = self.data.revision();
        if revision.is_none() || revision != self.listed_at {
            self.listed.clear();
            self.listed_at = revision;
        }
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
    use gpui::VisualTestContext;

    #[gpui::test]
    fn reading_the_spaces_leaves_the_folds_for_the_tree_to_prune(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let gone = RowId::from("gone");
        let kept = |this: &Sidebar| this.tree.folded().any(|row| row == &gone);
        sidebar.update(cx, |this, _| {
            this.tree.toggle_fold(&gone);
            this.listed.clear();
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
        let reads_after = |cx: &mut VisualTestContext, host: &str, revision: u64| {
            let before = recorder.trees_read();
            recorder.show_host(host);
            recorder.at_revision(revision);
            sidebar.update(cx, Sidebar::data_changed);
            cx.run_until_parked();
            recorder.trees_read() - before
        };
        let first = reads_after(&mut *cx, "local", 1);
        assert!(first > 0, "a new revision is read");
        assert_eq!(
            reads_after(&mut *cx, "local", 1),
            0,
            "a switch reads nothing"
        );
        assert_eq!(reads_after(&mut *cx, "devbox", 1), first, "a host once");
        assert_eq!(reads_after(&mut *cx, "local", 1), 0, "and not again");
        assert_eq!(reads_after(&mut *cx, "devbox", 1), 0, "either way");
        assert_eq!(reads_after(&mut *cx, "devbox", 2), first, "new data is");
    }
}
