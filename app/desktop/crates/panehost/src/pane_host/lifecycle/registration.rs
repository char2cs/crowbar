use layout::Layout;
use protocol::{Lifecycle, PaneId, PaneTypeId, Params, ShellFrame};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::panel::sidebar_panel::instance_of;
use crate::pane_host::slot::HostEvent;

impl PaneHost {
    pub(super) fn registered(
        &mut self,
        pane: PaneId,
        type_id: &PaneTypeId,
        layout: &Layout,
    ) -> Result<Vec<HostEvent>> {
        self.on_register(&pane, type_id, layout)?;
        let mounted = self.panes.get(&pane).is_some_and(PaneRuntime::is_mounted);
        Ok(mounted
            .then_some(HostEvent::Mounted { pane })
            .into_iter()
            .collect())
    }

    pub(super) fn page_keyed(
        &mut self,
        pane: PaneId,
        params: Params,
    ) -> HostEvent {
        if let Some(runtime) = self.panes.get_mut(&pane) {
            runtime.page_params = Some(params.clone());
        }
        HostEvent::ParamsChanged { pane, params }
    }

    fn on_register(
        &mut self,
        pane: &PaneId,
        type_id: &PaneTypeId,
        layout: &Layout,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        if &runtime.type_id != type_id {
            let message = format!(
                "page registered as {type_id} but was opened as {}",
                runtime.type_id
            );
            return self.fail(pane, message);
        }
        runtime.phase = PanePhase::Mounted;
        let mount = runtime.lifecycle_frame(
            pane,
            Lifecycle::Mount,
            instance_of(&self.panels, layout, pane),
        );
        runtime.discard_state = false;
        self.send(pane, &mount)?;
        self.send_context(pane)?;
        self.route_activation(layout)
    }

    fn send_context(
        &self,
        pane: &PaneId,
    ) -> Result<()> {
        if !self.keybindings.is_empty() {
            let bindings = self.keybindings.clone();
            self.send(pane, &ShellFrame::Keybindings { bindings })?;
        }
        if let Some(tokens) = self.theme.clone() {
            self.send(pane, &ShellFrame::Theme { tokens })?;
        }
        [
            self.breakpoints_context(),
            self.chat_zoom_context(),
            self.settings_context(),
            self.paired_hosts_context(),
        ]
        .into_iter()
        .flatten()
        .try_for_each(|frame| self.send(pane, &frame))
    }
}

#[cfg(test)]
mod tests {
    use webview::{Call, Visibility};

    use super::*;
    use crate::pane_host::reconcile::PaneDisplay;
    use crate::test_support::{fixture, instance, lifecycle_events, register};

    #[test]
    fn a_page_that_registers_is_reported_mounted_and_one_of_the_wrong_type_is_not() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        let wrong = register(&mut f, "p1", "core.term");
        assert!(wrong.is_empty(), "{wrong:?}");
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        let pane = PaneId::new("p1").unwrap();
        assert_eq!(
            register(&mut f, "p1", "core.chat"),
            [HostEvent::Mounted { pane }]
        );
    }

    #[test]
    fn a_page_that_registers_the_wrong_type_fails_inside_its_own_frame() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        register(&mut f, "p1", "core.term");
        assert!(
            matches!(
                f.host.display(&PaneId::new("p1").unwrap()),
                PaneDisplay::Error { .. }
            ),
            "error display"
        );
        assert!(
            matches!(
                f.mock.calls().last(),
                Some(Call::SetVisibility {
                    visibility: Visibility::Hidden,
                    ..
                })
            ),
            "web view hidden"
        );
        assert!(lifecycle_events(&f.mock).is_empty(), "never mounted");
    }
}
