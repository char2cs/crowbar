use std::rc::Rc;

use gpui::App;
use sidebar::{Attention, Command, Error, HostId, Project, ScopeSync};

use crate::panels::chats::visible::listed_space::ListedSpace;
use crate::panels::chats::visible::listing_index::{Listed, ListingIndex};
use crate::sidebar::Sidebar;

#[derive(Debug)]
pub(crate) enum Listing {
    Read(Rc<ListingIndex>),
    Pruned(Rc<ListingIndex>),
}

impl Listing {
    fn index(&self) -> &Rc<ListingIndex> {
        match self {
            Self::Read(index) | Self::Pruned(index) => index,
        }
    }
}

impl Sidebar {
    pub(crate) fn listed(&mut self) -> Listed {
        let host = self.data.shown_host();
        if let Some(Listing::Pruned(index)) = self.listed.get(&host) {
            return index.spaces();
        }
        let index = self.index_on(host.clone());
        let spaces = index.spaces();
        self.forget_gone(&spaces);
        self.listed.insert(host, Listing::Pruned(index));
        spaces
    }

    fn forget_gone(
        &mut self,
        shown: &Listed,
    ) {
        let hosts: Vec<HostId> = self.data.hosts().into_iter().map(|host| host.id).collect();
        if hosts
            .iter()
            .any(|host| self.data.sync_on(host) != ScopeSync::Ready)
        {
            return;
        }
        let here = self.data.shown_host();
        let elsewhere = hosts.into_iter().filter(|host| Some(host) != here.as_ref());
        let others: Vec<Listed> = elsewhere.map(|host| self.spaces_on(Some(host))).collect();
        let all = std::iter::once(shown).chain(&others);
        let rows = all.flat_map(|spaces| spaces.iter().flat_map(|(_, tree)| &tree.rows));
        self.tree.reconcile(rows.map(|row| &row.id));
    }

    pub(crate) fn active_listed(&mut self) -> Option<ListedSpace> {
        let project = self.data.active_project()?;
        let listed = self.listed();
        let at = listed.iter().position(|(space, _)| space.id == project)?;
        Some(ListedSpace { listed, at })
    }

    pub(crate) fn space_attention(
        &mut self,
        project: &Project,
    ) -> Attention {
        let index = self.index_on(Some(project.host.clone()));
        index.attention(&project.id)
    }

    pub(crate) fn read_spaces(&mut self) -> Listed {
        self.spaces_on(self.data.shown_host())
    }

    pub(crate) fn spaces_on(
        &mut self,
        host: Option<HostId>,
    ) -> Listed {
        self.index_on(host).spaces()
    }

    pub(crate) fn index_on(
        &mut self,
        host: Option<HostId>,
    ) -> Rc<ListingIndex> {
        if let Some(listing) = self.listed.get(&host) {
            return Rc::clone(listing.index());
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
        let index = Rc::new(ListingIndex::of(spaces));
        self.listed.insert(host, Listing::Read(Rc::clone(&index)));
        index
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
    use crate::test_support::Recorder;
    use crate::test_support::plain;
    use crate::test_support::prelude::*;
    use gpui::{Entity, VisualTestContext};
    use sidebar::{Nesting, Row, RowKind};

    fn lend_a_folder_on_devbox(recorder: &Recorder) {
        let mut repo = Row::new("box-repo", RowKind::Folder, 0, "box");
        repo.nesting = Nesting::Parent;
        recorder.lend("devbox", "box");
        recorder.fill(
            "box",
            vec![repo, Row::new("box-thread", RowKind::Chat, 1, "Fix")],
        );
    }

    fn list_host(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        host: &str,
        recorder: &Recorder,
    ) {
        recorder.show_host(host);
        sidebar.update(cx, |this, _| {
            this.listed.clear();
            this.listed();
        });
    }

    const SPACES: [&str; 10] = [
        "inv", "website", "api", "s4", "s5", "s6", "s7", "s8", "s9", "s10",
    ];
    const ROWS_EACH: usize = 50;
    const FRAMES: usize = 20;

    fn row_id(
        space: &str,
        nth: usize,
    ) -> RowId {
        RowId::from(format!("{space}-{nth}").as_str())
    }

    fn fifty_rows(space: &str) -> Vec<Row> {
        let row = |nth| Row::new(row_id(space, nth), RowKind::Folder, 0, "row");
        let mut rows: Vec<Row> = (0..ROWS_EACH).map(row).collect();
        rows[ROWS_EACH - 1].attention = Attention::Failed;
        rows
    }

    fn five_hundred_rows(
        cx: &mut TestAppContext
    ) -> (Rc<Recorder>, Entity<Sidebar>, &mut VisualTestContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        for space in SPACES.iter().skip(3) {
            recorder.lend("local", space);
        }
        for space in SPACES {
            recorder.fill(space, fifty_rows(space));
        }
        sidebar.update(cx, |this, cx| {
            this.listed.clear();
            cx.notify();
        });
        cx.run_until_parked();
        (recorder, sidebar, cx)
    }

    fn index_of(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> Rc<ListingIndex> {
        sidebar.update(cx, |this, _| this.index_on(this.data.shown_host()))
    }

    fn indexes_over_frames(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> usize {
        let mut held: Vec<Rc<ListingIndex>> = vec![index_of(sidebar, cx)];
        for _ in 0..FRAMES {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
            held.push(index_of(sidebar, cx));
        }
        held.dedup_by(|a, b| Rc::ptr_eq(a, b));
        held.len()
    }

    #[gpui::test]
    fn five_hundred_rows_are_indexed_once_however_often_they_are_drawn(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = five_hundred_rows(cx);
        let read = recorder.trees_read();
        assert_eq!(indexes_over_frames(&sidebar, cx), 1);
        assert_eq!(recorder.trees_read(), read, "no tree is read to draw");
    }

    #[gpui::test]
    fn the_index_answers_for_every_row_and_space_of_its_listing(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = five_hundred_rows(cx);
        let index = index_of(&sidebar, cx);
        let found = SPACES
            .iter()
            .flat_map(|space| (0..ROWS_EACH).map(move |nth| row_id(space, nth)))
            .filter(|id| index.row(id).is_some_and(|row| &row.id == id))
            .count();
        assert_eq!(found, SPACES.len() * ROWS_EACH);
        for space in SPACES {
            let worst = index.attention(&ProjectId::from(space));
            assert_eq!(worst, Attention::Failed, "{space}");
        }
        assert_eq!(index.attention(&ProjectId::from("gone")), Attention::Quiet);
    }

    #[gpui::test]
    fn folds_on_another_host_survive_switching_away_and_back(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        lend_a_folder_on_devbox(&recorder);
        list_host(&sidebar, cx, "devbox", &recorder);
        sidebar.update(cx, |this, _| {
            this.tree.toggle_fold(&plain("box-repo"));
            this.tree.toggle_fold(&plain("gone"));
        });
        let saved =
            |cx: &mut VisualTestContext| sidebar.read_with(cx, |this, _| this.preferences().folded);
        list_host(&sidebar, cx, "local", &recorder);
        assert_eq!(saved(cx), ["box-repo"], "only the vanished row is pruned");
        list_host(&sidebar, cx, "devbox", &recorder);
        assert_eq!(saved(cx), ["box-repo"], "still folded on return");
    }

    #[gpui::test]
    fn nothing_is_pruned_while_a_host_has_not_loaded(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        recorder.keep_loading("devbox");
        sidebar.update(cx, |this, _| this.tree.toggle_fold(&plain("gone")));
        list_host(&sidebar, cx, "local", &recorder);
        let kept = |cx: &mut VisualTestContext| {
            sidebar.read_with(cx, |this, _| this.tree.folded().count())
        };
        assert_eq!(kept(cx), 1, "its rows are not known yet");
        recorder.finish_loading();
        list_host(&sidebar, cx, "local", &recorder);
        assert_eq!(kept(cx), 0, "known now");
    }

    #[gpui::test]
    fn reading_the_spaces_leaves_the_folds_for_the_tree_to_prune(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let gone = RowId::from("gone");
        let kept = |this: &Sidebar| this.tree.folded().any(|row| row == &gone);
        sidebar.update(cx, |this, _| {
            this.tree.toggle_fold(&plain(gone.as_str()));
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
        assert_eq!(reads_after(&mut *cx, "devbox", 1), 0, "every host at once");
        assert_eq!(reads_after(&mut *cx, "local", 1), 0, "and not again");
        assert_eq!(reads_after(&mut *cx, "devbox", 1), 0, "either way");
        assert!(reads_after(&mut *cx, "devbox", 2) > 0, "new data is");
    }
}
