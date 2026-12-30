use layout::Layout;
use protocol::{Lifecycle, PaneId, PaneTypeId};
use webview::{Bounds, Corners, Visibility};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::keeps::Keeps;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::reconcile::{LayoutSnapshot, VisiblePane};
use crate::pane_host::slot::Id;

const NOWHERE: Bounds = Bounds {
    x: 0.0,
    y: 0.0,
    width: 0.0,
    height: 0.0,
};

impl PaneHost {
    pub fn keep_ready(
        &mut self,
        type_id: PaneTypeId,
    ) {
        self.kept_ready = Some(type_id);
    }

    pub(crate) fn let_go(
        &mut self,
        pane: &PaneId,
    ) -> Result<()> {
        let Some(slot) = self.reusable(pane) else {
            return self.release_slot(pane);
        };
        let Some(page) = self.pool.get(slot) else {
            return Ok(());
        };
        let (view, parent) = (page.handle.id(), page.parent);
        let hidden = page.handle.set_visibility(Visibility::Hidden);
        let keys = self.hand_back_keys(slot, (view, parent));
        let ready = self.add_ready()?;
        self.hand_over(pane, &ready).and(keys)?;
        Ok(hidden?)
    }

    fn reusable(
        &self,
        pane: &PaneId,
    ) -> Option<Id> {
        let runtime = self.panes.get(pane)?;
        let is_kept = self.kept_ready.as_ref() == Some(&runtime.type_id);
        let is_well = runtime.is_mounted();
        runtime.slot.filter(|_| is_kept && is_well)
    }

    fn add_ready(&mut self) -> Result<PaneId> {
        let stamp = self.stamp_shown();
        let pane = PaneId::new(format!("ready:{stamp}"))?;
        if let Some(type_id) = self.kept_ready.clone() {
            let mut runtime = PaneRuntime::new(type_id);
            runtime.keeps = Keeps::AnEmptyPage;
            runtime.last_shown = stamp;
            self.panes.insert(pane.clone(), runtime);
        }
        Ok(pane)
    }

    pub(super) fn ready_pages(&self) -> Vec<PaneId> {
        let mut ready: Vec<_> = self
            .panes
            .iter()
            .filter(|(_, runtime)| runtime.keeps == Keeps::AnEmptyPage)
            .collect();
        ready.sort_by_key(|(_, runtime)| runtime.last_shown);
        ready.into_iter().map(|(id, _)| id.clone()).collect()
    }

    pub(crate) fn ready_for(
        &self,
        type_id: &PaneTypeId,
    ) -> Option<PaneId> {
        let is_kept = self.kept_ready.as_ref() == Some(type_id);
        let mut ready = self.ready_pages().into_iter();
        ready.find(|page| is_kept && self.phase_of(page) == Some(&PanePhase::Empty))
    }

    fn phase_of(
        &self,
        pane: &PaneId,
    ) -> Option<&PanePhase> {
        self.panes.get(pane).map(|runtime| &runtime.phase)
    }

    pub(crate) fn keep_one_ready(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Result<()> {
        let Some(type_id) = self.kept_ready.clone() else {
            return Ok(());
        };
        let ready = self.ready_pages();
        let kept = ready.iter().find(|page| {
            let phase = self.phase_of(page);
            matches!(phase, Some(PanePhase::Empty | PanePhase::Loading))
        });
        for page in ready.iter().filter(|page| Some(*page) != kept) {
            self.close(page, snapshot.layout)?;
            self.panes.remove(page);
        }
        if kept.is_some() {
            return Ok(());
        }
        self.load_ready(&type_id, snapshot)
    }

    fn load_ready(
        &mut self,
        type_id: &PaneTypeId,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Result<()> {
        let Some(pane_type) = self.registry.get(type_id).cloned() else {
            return Ok(());
        };
        self.make_room_for_one(snapshot)?;
        if self.is_full() {
            return Ok(());
        }
        let page = VisiblePane::whole(self.add_ready()?, NOWHERE, Corners::default());
        let parent = snapshot.key.parent;
        self.assign_slot(parent, &pane_type, (&page, snapshot.layout))
    }

    pub(crate) fn close(
        &mut self,
        pane: &PaneId,
        layout: &Layout,
    ) -> Result<()> {
        let sent = self.send_lifecycle(pane, Lifecycle::Destroy, layout);
        self.release_slot(pane).and(sent)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{Fixture, fixture, frames_sent, instance, register};
    use protocol::ShellFrame;
    use webview::Call;

    const CHAT: &str = "core.chat";
    const CASES: [(&str, Lifecycle); 2] = [("t1", Lifecycle::Park), ("t2", Lifecycle::Mount)];
    const THREADS: [&str; 3] = ["t1", "t2", "t3"];

    fn kept_ready() -> Fixture {
        let mut f = fixture();
        f.host.keep_ready(PaneTypeId::new(CHAT).unwrap());
        f
    }

    fn show(
        f: &mut Fixture,
        id: &str,
    ) {
        let panes = THREADS.map(|id| instance(id, CHAT));
        f.sync(&panes, &[id], Some(id));
    }

    fn ready(f: &Fixture) -> PaneId {
        let ready = f.host.ready_pages();
        assert_eq!(ready.len(), 1, "{ready:?}");
        ready[0].clone()
    }

    fn open_first(f: &mut Fixture) {
        show(f, "t1");
        register(f, "t1", CHAT);
        let ready = ready(f);
        register(f, ready.as_str(), CHAT);
    }

    fn pages_loaded(f: &Fixture) -> usize {
        let calls = f.mock.calls();
        let loads = calls.iter().filter(|c| matches!(c, Call::Navigate { .. }));
        loads.count()
    }

    fn told(f: &Fixture) -> Vec<(String, Lifecycle)> {
        let frames = frames_sent(&f.mock).into_iter();
        let told = frames.filter_map(|frame| match frame {
            ShellFrame::Lifecycle { pane_id, event, .. } => {
                Some((pane_id.as_str().to_owned(), event))
            },
            _ => None,
        });
        told.collect()
    }

    #[test]
    fn beside_the_open_thread_a_second_page_is_loaded_and_told_nothing() {
        let mut f = kept_ready();
        open_first(&mut f);
        assert_eq!(f.host.web_view_count(), 2);
        assert!(
            told(&f).iter().all(|(pane, _)| pane == "t1"),
            "{:?}",
            told(&f)
        );
    }

    #[test]
    fn the_ready_page_takes_the_next_thread_and_the_old_page_becomes_the_ready_one() {
        let mut f = kept_ready();
        open_first(&mut f);
        let (old, waiting) = (f.view_of("t1"), f.view_of(ready(&f).as_str()));
        show(&mut f, "t2");
        assert_eq!(f.view_of("t2"), waiting, "it was waiting");
        assert_eq!(f.view_of(ready(&f).as_str()), old, "it was emptied");
        for (pane, event) in CASES {
            assert!(told(&f).contains(&(pane.to_owned(), event)), "{pane}");
        }
        show(&mut f, "t3");
        assert_eq!(f.view_of("t3"), old, "and takes the thread after that");
        assert_eq!((pages_loaded(&f), f.host.web_view_count()), (2, 2));
    }

    #[test]
    fn a_ready_page_that_is_still_loading_is_not_handed_a_thread() {
        let mut f = kept_ready();
        show(&mut f, "t1");
        register(&mut f, "t1", CHAT);
        let loading = f.view_of(ready(&f).as_str());
        show(&mut f, "t2");
        assert_ne!(f.view_of("t2"), loading);
        assert_eq!(f.view_of(ready(&f).as_str()), loading);
    }

    #[test]
    fn a_page_that_shows_nothing_yet_leaves_with_its_thread() {
        let mut f = kept_ready();
        show(&mut f, "t1");
        show(&mut f, "t2");
        assert_eq!(f.host.web_view_count(), 2, "the open one and the ready one");
    }
}
