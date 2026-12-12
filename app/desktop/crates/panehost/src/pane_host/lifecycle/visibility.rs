use layout::Layout;
use protocol::{Lifecycle, PaneId, PaneTypeId};
use webview::Visibility;

use crate::catalog::PaneKind;
use crate::catalog::PaneLifecycle;
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_phase::PanePhase;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::stage::Stage;
use crate::pane_host::picture::freeze::Freeze;
use crate::pane_host::reconcile::Failures;
use crate::pane_host::reconcile::LayoutSnapshot;
use crate::pane_host::sidebar_panel::instance_of;
use crate::slot::HostEvent;

impl PaneHost {
    pub(crate) fn retire_removed(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
        failures: &mut Failures,
    ) {
        let gone: Vec<PaneId> = self
            .panes
            .keys()
            .filter(|id| instance_of(&self.panels, snapshot.layout, id).is_none())
            .cloned()
            .collect();
        for pane in gone {
            failures.note(self.send_lifecycle(&pane, Lifecycle::Destroy, snapshot.layout));
            failures.note(self.release_slot(&pane));
            self.panes.remove(&pane);
        }
    }

    pub(crate) fn track(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
        id: &PaneId,
    ) {
        let Some(instance) = instance_of(&self.panels, snapshot.layout, id) else {
            return;
        };
        let kind = snapshot
            .kinds
            .kind_of(id)
            .unwrap_or_else(|| self.type_kind(&instance.type_id));
        let runtime = self
            .panes
            .entry(id.clone())
            .or_insert_with(|| PaneRuntime::new(instance.type_id.clone()));
        runtime.kind = kind;
    }

    pub(crate) fn hide_unlisted(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
        events: &mut Vec<HostEvent>,
        failures: &mut Failures,
    ) {
        let leaving: Vec<PaneId> = self
            .panes
            .iter()
            .filter(|(id, runtime)| {
                runtime.is_visible() && !snapshot.visible.iter().any(|visible| &visible.pane == *id)
            })
            .map(|(id, _)| id.clone())
            .collect();
        for pane in leaving {
            failures.note(self.leave(&pane, events, snapshot.layout));
        }
    }

    fn type_kind(
        &self,
        type_id: &PaneTypeId,
    ) -> PaneKind {
        self.registry
            .get(type_id)
            .map_or(PaneKind::Web, |pane_type| pane_type.kind)
    }

    pub(crate) fn lifecycle_of(
        &self,
        type_id: &PaneTypeId,
    ) -> PaneLifecycle {
        self.registry
            .get(type_id)
            .map_or(PaneLifecycle::Parkable, |pane_type| pane_type.lifecycle)
    }

    pub(crate) fn leave(
        &mut self,
        pane: &PaneId,
        events: &mut Vec<HostEvent>,
        layout: &Layout,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get(pane) else {
            return Ok(());
        };
        let mut lifecycle = self.lifecycle_of(&runtime.type_id);
        if held_off_screen(layout, pane) {
            lifecycle = PaneLifecycle::KeepAlive;
        }
        match lifecycle {
            PaneLifecycle::KeepAlive => self.hide_in_place(pane, layout),
            PaneLifecycle::Parkable => {
                let sent = self.send_lifecycle(pane, Lifecycle::Park, layout);
                self.release_slot(pane).and(sent)
            },
            PaneLifecycle::DestroyOnHide => {
                let sent = self.send_lifecycle(pane, Lifecycle::Destroy, layout);
                let released = self.release_slot(pane);
                self.discard_state(pane, events);
                released.and(sent)
            },
        }
    }

    pub(crate) fn hide_in_place(
        &mut self,
        pane: &PaneId,
        layout: &Layout,
    ) -> Result<()> {
        if self
            .panes
            .get(pane)
            .is_some_and(|r| r.stage == Stage::Active)
        {
            self.set_activation(pane, Stage::Shown, layout)?;
        }
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        runtime.stage = Stage::Hidden;
        runtime.freeze = Freeze::Live;
        match runtime.slot.and_then(|id| self.pool.get(id)) {
            Some(slot) => Ok(slot.handle.set_visibility(Visibility::Hidden)?),
            None => Ok(()),
        }
    }

    pub(crate) fn discard_state(
        &mut self,
        pane: &PaneId,
        events: &mut Vec<HostEvent>,
    ) {
        if let Some(runtime) = self.panes.get_mut(pane) {
            runtime.discard_state = true;
            events.push(HostEvent::StateDiscarded { pane: pane.clone() });
        }
    }

    pub(crate) fn send_lifecycle(
        &mut self,
        pane: &PaneId,
        event: Lifecycle,
        layout: &Layout,
    ) -> Result<()> {
        let runtime = self.panes.get_mut(pane);
        let Some(runtime) = runtime.filter(|runtime| runtime.is_mounted()) else {
            return Ok(());
        };
        let frame = runtime.lifecycle_frame(pane, event, instance_of(&self.panels, layout, pane));
        self.send(pane, &frame)
    }

    pub(crate) fn refresh_native_visibility(
        &self,
        pane: &PaneId,
    ) -> Result<()> {
        self.panes
            .get(pane)
            .map_or(Ok(()), |runtime| self.set_native_visibility(runtime))
    }

    pub(crate) fn set_native_visibility(
        &self,
        runtime: &PaneRuntime,
    ) -> Result<()> {
        let Some(slot) = runtime.slot.and_then(|id| self.pool.get(id)) else {
            return Ok(());
        };
        let failed = matches!(
            runtime.phase,
            PanePhase::Failed(_) | PanePhase::NeedsApproval(_)
        );
        let seen = runtime.is_visible() && !failed;
        let visibility = match (seen, runtime.freeze.covers()) {
            (false, _) => Visibility::Hidden,
            (true, true) => Visibility::Covered,
            (true, false) => Visibility::Shown,
        };
        Ok(slot.handle.set_visibility(visibility)?)
    }
}

fn held_off_screen(
    layout: &Layout,
    pane: &PaneId,
) -> bool {
    let group = layout.tab_of(pane).and_then(|tab| tab.group_of(pane));
    let composing = layout.composers().any(|(_, held)| &held.pane_id == pane);
    composing || group.is_some_and(|group| group.tucks_away(pane))
}

#[cfg(test)]
mod tests {
    use layout::Command;
    use protocol::Params;
    use webview::{Bounds, Call, Visibility};

    use super::*;
    use crate::pane_host::reconcile::Keyboard;
    use crate::pane_host::reconcile::{Covered, Overlays, PaneDisplay, PaneKinds};
    use crate::test_support::fixture::Fixture;
    use crate::test_support::*;
    use layout::EditorView;

    const SHOWN: (Option<&str>, Keyboard) = (Some("n"), Keyboard::Pane);
    const AWAY: (Option<&str>, Keyboard) = (None, Keyboard::Pane);

    fn composer_on_screen() -> (Fixture, Layout) {
        let mut f = fixture();
        let layout = composing(instance("n", "core.chat"));
        f.sync_layout(layout.clone(), &["n"], SHOWN);
        register(&mut f, "n", "core.chat");
        (f, layout)
    }

    #[test]
    fn a_composer_that_stops_being_visible_is_hidden_not_destroyed() {
        let (mut f, layout) = composer_on_screen();
        let events = f.sync_layout(layout, &[], AWAY);
        assert!(events.is_empty(), "no state is discarded: {events:?}");
        assert_eq!(
            lifecycle_events(&f.mock),
            [Lifecycle::Mount, Lifecycle::Activate, Lifecycle::Deactivate],
            "neither parked nor destroyed"
        );
        let held = f.host.panes.get(&PaneId::new("n").unwrap());
        assert!(
            held.is_some_and(|pane| pane.slot.is_some()),
            "its view kept"
        );
    }

    #[test]
    fn a_composer_shown_again_is_activated_with_its_current_params() {
        let (mut f, mut layout) = composer_on_screen();
        f.sync_layout(layout.clone(), &[], AWAY);
        let params = Params::default().with("threadId", "draft-2").unwrap();
        let renamed = Command::SetPaneParams {
            pane: PaneId::new("n").unwrap(),
            params: params.clone(),
        };
        layout.apply(renamed).unwrap();
        f.sync_layout(layout, &["n"], SHOWN);
        assert_eq!(last_lifecycle(&f.mock), Some((Lifecycle::Activate, params)));
        let mounts = lifecycle_events(&f.mock);
        let mounts = mounts.iter().filter(|event| **event == Lifecycle::Mount);
        assert_eq!(mounts.count(), 1, "the same page");
    }

    #[test]
    fn keep_alive_panes_are_hidden_not_parked() {
        let mut f = fixture();
        let panes = [instance("t", "core.term"), instance("c", "core.chat")];
        f.sync(&panes, &["t"], Some("t"));
        register(&mut f, "t", "core.term");
        f.sync(&panes, &["c"], Some("c"));
        let events = lifecycle_events(&f.mock);
        assert_eq!(
            events,
            [Lifecycle::Mount, Lifecycle::Activate, Lifecycle::Deactivate],
            "deactivated, never parked"
        );
        assert_eq!(
            f.host.web_view_count(),
            2,
            "its web view stays alive beside the chat's"
        );
        assert_eq!(
            f.host.display(&PaneId::new("t").unwrap()),
            PaneDisplay::Empty,
            "nothing drawn for it"
        );
    }

    fn view_calls(
        f: &Fixture,
        from: usize,
    ) -> Vec<&'static str> {
        f.mock.calls()[from..]
            .iter()
            .filter_map(|call| match call {
                Call::SetVisibility { visibility, .. } => Some(match visibility {
                    Visibility::Hidden => "hide",
                    Visibility::Covered => "cover",
                    Visibility::Shown => "show",
                }),
                Call::Focus { .. } => Some("focus"),
                Call::FocusParent { .. } => Some("focus_parent"),
                _ => None,
            })
            .collect()
    }

    #[test]
    fn a_covered_pane_s_web_view_is_covered_in_place_and_the_shell_keeps_the_keys_until_it_is_shown()
     {
        let mut f = fixture();
        let panes = [instance("c", "core.chat")];
        f.sync(&panes, &["c"], Some("c"));
        register(&mut f, "c", "core.chat");
        let shown = f.mock.calls().len();
        let everything = Overlays {
            covered: Covered::Everything,
            cutout: None,
            spared: None,
            typing: false,
        };
        f.sync_under(&panes, &["c"], everything);
        f.freeze_covered();
        assert_eq!(
            view_calls(&f, shown),
            ["show", "focus_parent", "show", "cover"],
            "covered once its picture is drawn"
        );
        let covered = f.mock.calls().len();
        f.sync(&panes, &["c"], Some("c"));
        assert_eq!(view_calls(&f, covered), ["show", "focus"], "uncovered");
        assert_eq!(
            lifecycle_events(&f.mock),
            [Lifecycle::Mount, Lifecycle::Activate],
            "never parked nor deactivated"
        );
    }

    #[test]
    fn the_handle_s_hole_is_cut_from_the_view_under_it_and_filled_when_it_goes() {
        let mut f = fixture();
        let panes = [instance("c", "core.chat")];
        let handle = Bounds {
            x: 125.5,
            y: 10.0,
            width: 69.0,
            height: 21.0,
        };
        let hole = Bounds {
            x: 115.5,
            y: 0.0,
            width: 69.0,
            height: 11.0,
        };
        let cut = |cutout| Overlays {
            cutout,
            ..Overlays::default()
        };
        f.sync_under(&panes, &["c"], cut(Some(handle)));
        f.sync_under(&panes, &["c"], cut(Some(handle)));
        f.sync_under(&panes, &["c"], cut(None));
        let cuts: Vec<Option<Bounds>> = f
            .mock
            .calls()
            .iter()
            .filter_map(|call| match call {
                Call::SetCutout { hole, .. } => Some(*hole),
                _ => None,
            })
            .collect();
        assert_eq!(cuts, [Some(hole), Some(hole), None], "cut, then filled");
    }

    #[test]
    fn a_shown_pane_s_web_view_rounds_the_corners_the_shell_gave() {
        let mut f = fixture();
        f.sync(&[instance("c", "core.chat")], &["c"], Some("c"));
        let rounded = f.mock.calls().iter().any(
            |call| matches!(call, Call::SetCorners { corners, .. } if (corners.top_left - 9.0).abs() < 0.01),
        );
        assert!(rounded, "{:?}", f.mock.calls());
    }

    #[test]
    fn a_native_pane_gets_no_web_view_and_no_lifecycle() {
        let mut f = fixture();
        let mut native = pane_type("core.native", PaneLifecycle::KeepAlive);
        native.kind = PaneKind::Native;
        f.host.registry_mut().register(native).unwrap();
        let pane = instance("n1", "core.native");
        f.sync(std::slice::from_ref(&pane), &["n1"], Some("n1"));
        assert!(
            f.mock.calls().is_empty(),
            "no web view: {:?}",
            f.mock.calls()
        );
        assert_eq!(
            f.host.display(&pane.pane_id),
            PaneDisplay::Native,
            "display"
        );
        f.sync(&[pane], &[], None);
        assert!(f.mock.calls().is_empty(), "still none after hiding");
    }

    #[test]
    fn focusing_a_native_pane_takes_keyboard_focus_from_the_web_view() {
        let mut f = fixture();
        let mut native = pane_type("core.native", PaneLifecycle::KeepAlive);
        native.kind = PaneKind::Native;
        f.host.registry_mut().register(native).unwrap();
        let panes = [instance("c1", "core.chat"), instance("n1", "core.native")];
        f.sync(&panes, &["c1", "n1"], Some("c1"));
        let before = f.mock.calls().len();
        f.sync(&panes, &["c1", "n1"], Some("n1"));
        let calls = f.mock.calls();
        let returned = calls
            .iter()
            .skip(before)
            .any(|call| matches!(call, Call::FocusParent { .. }));
        assert!(returned, "{calls:?}");
    }

    #[derive(Debug)]
    struct Says(&'static str, PaneKind);

    impl PaneKinds for Says {
        fn kind_of(
            &self,
            pane: &PaneId,
        ) -> Option<PaneKind> {
            (pane.as_str() == self.0).then_some(self.1)
        }
    }

    #[test]
    fn the_shell_decides_per_pane_whether_a_page_or_a_native_view_draws_it() {
        let cases = [
            ("n1", "core.native", PaneKind::Web, 1, PaneDisplay::Web),
            ("c1", "core.chat", PaneKind::Native, 0, PaneDisplay::Native),
        ];
        for (id, type_id, kind, views, display) in cases {
            let mut f = fixture();
            let mut native = pane_type("core.native", PaneLifecycle::KeepAlive);
            native.kind = PaneKind::Native;
            f.host.registry_mut().register(native).unwrap();
            let pane = instance(id, type_id);
            f.sync_kinds(std::slice::from_ref(&pane), &[id], &Says(id, kind));
            assert_eq!(
                f.host.web_view_count(),
                views,
                "{type_id} drawn as {kind:?}"
            );
            assert_eq!(f.host.display(&pane.pane_id), display, "{type_id}");
        }
    }

    #[test]
    fn a_hidden_ide_keeps_its_tab_s_page_until_it_is_shown_again() {
        let mut f = fixture();
        let panes = [instance("c", "core.chat"), instance("r", "ext.git.review")];
        f.sync(&panes, &["c", "r"], Some("r"));
        register(&mut f, "r", "ext.git.review");
        let mut layout = f.layout.clone();
        let chat = PaneId::new("c").unwrap();
        let set = |view| Command::SetEditorView {
            pane: chat.clone(),
            view,
        };
        layout.apply(set(EditorView::Closed)).unwrap();
        f.sync_layout(layout.clone(), &["c"], (Some("c"), Keyboard::Pane));
        layout.apply(set(EditorView::Open)).unwrap();
        f.sync_layout(layout, &["c", "r"], (Some("r"), Keyboard::Pane));
        let events = lifecycle_events(&f.mock);
        assert!(!events.contains(&Lifecycle::Park), "{events:?}");
        let mounts = events.iter().filter(|event| **event == Lifecycle::Mount);
        assert_eq!(mounts.count(), 1, "the same page");
    }

    const CASES: &[(&str, &str, Lifecycle)] = &[
        ("a parkable pane is parked", "core.chat", Lifecycle::Park),
        (
            "a keep-alive pane is only deactivated",
            "core.term",
            Lifecycle::Deactivate,
        ),
        (
            "a destroy-on-hide pane is destroyed",
            "core.scratch",
            Lifecycle::Destroy,
        ),
    ];

    #[test]
    fn hiding_a_pane_sends_the_event_its_lifecycle_calls_for() {
        for (name, type_id, expected) in CASES {
            let mut f = fixture();
            let panes = [instance("p", type_id)];
            f.sync(&panes, &["p"], Some("p"));
            register(&mut f, "p", type_id);
            f.sync(&panes, &[], None);
            assert_eq!(lifecycle_events(&f.mock).last(), Some(expected), "{name}");
        }
    }
}
