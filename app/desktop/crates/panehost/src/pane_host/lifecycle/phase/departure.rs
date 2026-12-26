use layout::Layout;
use protocol::{Lifecycle, PaneId};
use webview::Visibility;

use crate::catalog::PaneLifecycle;
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::phase::stage::Stage;
use crate::pane_host::page::picture::freeze::Freeze;
use crate::pane_host::slot::HostEvent;

impl PaneHost {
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
            PaneLifecycle::Parkable if self.is_warm(runtime) => self.hide_in_place(pane, layout),
            PaneLifecycle::Parkable => {
                let sent = self.send_lifecycle(pane, Lifecycle::Park, layout);
                self.release_slot(pane).and(sent)
            },
            PaneLifecycle::DestroyOnHide => {
                let sent = self.send_lifecycle(pane, Lifecycle::Destroy, layout);
                let released = self.release_slot(pane);
                self.end(pane, events);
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

    fn end(
        &mut self,
        pane: &PaneId,
        events: &mut Vec<HostEvent>,
    ) {
        if self.panels.remove(pane).is_some() {
            self.panes.remove(pane);
            return;
        }
        self.discard_state(pane, events);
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
}

fn held_off_screen(
    layout: &Layout,
    pane: &PaneId,
) -> bool {
    let group = layout.tab_of(pane).and_then(|tab| tab.group_of(pane));
    let composing = layout.composers().any(|(_, held)| &held.pane_id == pane);
    composing || group.is_some_and(|group| group.tucks_away(pane))
}

impl PaneHost {
    pub fn close_web_views(&mut self) -> Result<()> {
        self.panes.clear();
        self.pool.clear();
        Ok(self.factory.settle()?)
    }
}

#[cfg(test)]
mod tests {
    use protocol::Lifecycle;
    use webview::Call;

    use crate::test_support::{fixture, instance, lifecycle_events, register};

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
        (
            "a parkable extension pane is only deactivated",
            "ext.git.review",
            Lifecycle::Deactivate,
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

    #[test]
    fn every_web_view_is_destroyed_before_the_platform_settles() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        assert_eq!(f.host.web_view_count(), 1);
        f.host.close_web_views().unwrap();
        assert_eq!(f.host.web_view_count(), 0);
        let calls = f.mock.calls();
        let destroyed = calls
            .iter()
            .position(|call| matches!(call, Call::Destroy { .. }));
        let settled = calls.iter().position(|call| matches!(call, Call::Settle));
        assert!(destroyed.is_some(), "destroyed: {calls:?}");
        assert!(destroyed < settled, "then settled: {calls:?}");
    }
}
