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
        let kept = match kept.cloned() {
            Some(page) => Some(page),
            None => self.load_ready(&type_id, snapshot)?,
        };
        kept.map_or(Ok(()), |page| self.stand_aside(&page, snapshot.key.waiting))
    }

    fn stand_aside(
        &self,
        page: &PaneId,
        waiting: Option<Bounds>,
    ) -> Result<()> {
        let held = self.panes.get(page).and_then(|runtime| runtime.slot);
        let slot = held.and_then(|slot| self.pool.get(slot));
        let Some((bounds, slot)) = waiting.zip(slot) else {
            return Ok(());
        };
        let aside = VisiblePane::whole(page.clone(), bounds, Corners::default());
        slot.handle.place(aside.placement())?;
        Ok(slot.handle.set_visibility(Visibility::Shown)?)
    }

    fn load_ready(
        &mut self,
        type_id: &PaneTypeId,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Result<Option<PaneId>> {
        let Some(pane_type) = self.registry.get(type_id).cloned() else {
            return Ok(None);
        };
        self.make_room_for_one(snapshot)?;
        if self.is_full() {
            return Ok(None);
        }
        let room = snapshot.key.waiting.unwrap_or(NOWHERE);
        let page = VisiblePane::whole(self.add_ready()?, room, Corners::default());
        let parent = snapshot.key.parent;
        self.assign_slot(parent, &pane_type, (&page, snapshot.layout))?;
        Ok(Some(page.pane))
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
    use crate::pane_host::Keyboard;
    use crate::pane_host::reconcile::{PaneWindow, WindowLook};
    use crate::test_support::{Fixture, WINDOW, fixture, frames_sent, instance, register, window};
    use protocol::{SafeArea, SettingValues, ShellFrame, Surroundings, ThemeTokens};
    use webview::{Call, Placement};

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

    const ASIDE: Bounds = Bounds {
        x: 402.0,
        y: 103.0,
        width: 402.0,
        height: 737.0,
    };
    const LOWER: Bounds = Bounds {
        height: 700.0,
        ..ASIDE
    };

    fn show_waiting(
        f: &mut Fixture,
        id: &str,
        main: PaneWindow,
        waiting: Bounds,
    ) {
        let panes = THREADS.map(|id| instance(id, CHAT));
        f.sync_windows(
            &panes,
            vec![main.with_waiting(waiting)],
            (Some(id), Keyboard::Pane),
        );
    }

    fn opened_with_room(waiting: Bounds) -> Fixture {
        let mut f = kept_ready();
        show_waiting(&mut f, "t1", window(WINDOW, &["t1"]), waiting);
        register(&mut f, "t1", CHAT);
        let ready = ready(&f);
        register(&mut f, ready.as_str(), CHAT);
        show_waiting(&mut f, "t1", window(WINDOW, &["t1"]), waiting);
        f
    }

    fn stands(
        f: &Fixture,
        view: webview::Id,
    ) -> (Option<Placement>, Option<Visibility>) {
        let calls = f.mock.calls();
        let placed = calls.iter().rev().find_map(|call| match call {
            Call::Place { id, placement } if *id == view => Some(*placement),
            _ => None,
        });
        let seen = calls.iter().rev().find_map(|call| match call {
            Call::SetVisibility { id, visibility } if *id == view => Some(*visibility),
            _ => None,
        });
        (placed, seen)
    }

    fn aside(bounds: Bounds) -> (Option<Placement>, Option<Visibility>) {
        (Some(Placement::whole(bounds)), Some(Visibility::Shown))
    }

    #[test]
    fn a_waiting_page_stands_where_the_shell_says_and_follows_it() {
        let mut f = opened_with_room(ASIDE);
        let waiting = f.view_of(ready(&f).as_str());
        assert_eq!(stands(&f, waiting), aside(ASIDE));
        show_waiting(&mut f, "t1", window(WINDOW, &["t1"]), LOWER);
        assert_eq!(stands(&f, waiting), aside(LOWER));
    }

    #[test]
    fn a_shell_that_names_no_room_keeps_the_waiting_page_unseen() {
        let mut f = kept_ready();
        open_first(&mut f);
        show(&mut f, "t1");
        let waiting = f.view_of(ready(&f).as_str());
        assert_ne!(stands(&f, waiting).1, Some(Visibility::Shown));
    }

    #[test]
    fn the_page_that_let_its_thread_go_waits_there_too() {
        let mut f = opened_with_room(ASIDE);
        let old = f.view_of("t1");
        show_waiting(&mut f, "t2", window(WINDOW, &["t2"]), ASIDE);
        assert_eq!(f.view_of(ready(&f).as_str()), old);
        assert_eq!(stands(&f, old), aside(ASIDE));
    }

    fn dressed() -> PaneWindow {
        let tokens = ThemeTokens::default().with("theme-type", "dark").unwrap();
        window(WINDOW, &["t1"]).with_look(WindowLook {
            theme: Some(tokens),
            ..WindowLook::default()
        })
    }

    fn told_the_shell(f: &mut Fixture) {
        let surroundings = Surroundings {
            safe_area: SafeArea::default(),
            traits: Vec::new(),
        };
        f.host.set_surroundings(surroundings).unwrap();
        let settings = SettingValues::default().with("wordWrap", serde_json::json!(true));
        f.host.set_settings(settings.unwrap()).unwrap();
        show_waiting(f, "t1", dressed(), ASIDE);
    }

    fn heard(
        f: &Fixture,
        view: webview::Id,
    ) -> [bool; 4] {
        let frames = f.frames_to(view, 0);
        let any = |wanted: fn(&ShellFrame) -> bool| frames.iter().any(wanted);
        [
            any(|frame| matches!(frame, ShellFrame::Theme { .. })),
            any(|frame| matches!(frame, ShellFrame::Surroundings(_))),
            any(|frame| matches!(frame, ShellFrame::Settings { .. })),
            any(|frame| matches!(frame, ShellFrame::Lifecycle { .. })),
        ]
    }

    #[test]
    fn a_waiting_page_wears_what_changes_while_it_waits_and_still_has_no_thread() {
        let mut f = opened_with_room(ASIDE);
        let waiting = f.view_of(ready(&f).as_str());
        told_the_shell(&mut f);
        assert_eq!(heard(&f, waiting), [true, true, true, false]);
    }

    #[test]
    fn a_page_that_starts_to_wait_is_dressed_like_the_rest() {
        let mut f = kept_ready();
        show(&mut f, "t1");
        register(&mut f, "t1", CHAT);
        told_the_shell(&mut f);
        let late = ready(&f);
        register(&mut f, late.as_str(), CHAT);
        let waiting = f.view_of(late.as_str());
        assert_eq!(heard(&f, waiting), [true, true, true, false]);
    }
}
