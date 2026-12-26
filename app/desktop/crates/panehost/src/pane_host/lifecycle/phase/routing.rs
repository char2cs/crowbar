use layout::Layout;
use protocol::PaneId;

use super::activation::{lifecycle_for, wanted_stage};
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::phase::stage::Stage;
use crate::pane_host::page::ipc::page_calls::context_change;
use crate::pane_host::panel::sidebar_panel::instance_of;
use crate::pane_host::reconcile::Keyboard;

impl PaneHost {
    pub(crate) fn route_activation(
        &mut self,
        layout: &Layout,
    ) -> Result<()> {
        let focused = self.focused.as_ref();
        let changes: Vec<(PaneId, Stage)> = self
            .panes
            .iter()
            .filter(|(_, runtime)| runtime.is_visible())
            .map(|(id, runtime)| (id.clone(), wanted_stage(runtime, id, focused)))
            .filter(|(id, wanted)| self.needs_telling(id, *wanted, layout))
            .collect();
        changes
            .into_iter()
            .try_for_each(|(pane, stage)| self.set_activation(&pane, stage, layout))
    }

    fn needs_telling(
        &self,
        pane: &PaneId,
        wanted: Stage,
        layout: &Layout,
    ) -> bool {
        let behind =
            |runtime: &PaneRuntime| runtime.is_behind(instance_of(&self.panels, layout, pane));
        self.panes
            .get(pane)
            .is_some_and(|runtime| runtime.stage != wanted || behind(runtime))
    }

    pub(crate) fn set_activation(
        &mut self,
        pane: &PaneId,
        stage: Stage,
        layout: &Layout,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        runtime.stage = stage;
        let instance = instance_of(&self.panels, layout, pane);
        let moved = context_change(runtime, instance)?;
        let frame = runtime.lifecycle_frame(pane, lifecycle_for(stage), instance);
        let slot = runtime.slot;
        self.send(pane, &frame)?;
        moved.iter().try_for_each(|moved| self.send(pane, moved))?;
        match (stage, slot.and_then(|id| self.pool.get(id))) {
            (Stage::Active, Some(slot)) if self.keyboard == Keyboard::Pane => {
                Ok(slot.handle.focus()?)
            },
            _ => Ok(()),
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::{Lifecycle, PaneFrame, Params, encode};
    use webview::Call;

    use super::*;
    use crate::pane_host::slot::IpcMessage;
    use crate::test_support::{fixture, instance, last_lifecycle, lifecycle_events, register};

    fn about(thread: &str) -> Params {
        Params::default().with("threadId", thread).unwrap()
    }

    #[test]
    fn a_pane_is_told_again_when_its_params_change_while_it_stays_active() {
        let mut f = fixture();
        let mut chat = instance("p1", "core.chat");
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        chat.params = about("t2");
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        assert_eq!(
            last_lifecycle(&f.mock),
            Some((Lifecycle::Activate, about("t2")))
        );
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        let own = encode(&PaneFrame::SetParams {
            params: about("t3"),
        });
        f.ipc(IpcMessage {
            pane: PaneId::new("p1").unwrap(),
            text: own.unwrap(),
        });
        chat.params = about("t3");
        f.sync(std::slice::from_ref(&chat), &["p1"], Some("p1"));
        assert_eq!(
            lifecycle_events(&f.mock),
            [Lifecycle::Mount, Lifecycle::Activate, Lifecycle::Activate],
            "once for the shell's change, never for the page's own"
        );
    }

    #[test]
    fn a_page_takes_native_focus_on_activation_only_while_the_keyboard_is_the_pages() {
        let cases = [
            ("the pane holds the keyboard", Keyboard::Pane, true, false),
            ("the shell holds the keyboard", Keyboard::Shell, false, true),
        ];
        for (name, keyboard, focuses_page, returns_to_shell) in cases {
            let mut f = fixture();
            let panes = [instance("p1", "core.chat"), instance("p2", "core.chat")];
            f.sync(&panes, &["p1", "p2"], Some("p1"));
            register(&mut f, "p1", "core.chat");
            register(&mut f, "p2", "core.chat");
            let before = f.mock.calls().len();
            f.sync_with(&panes, &["p1", "p2"], (Some("p2"), keyboard));
            let calls = f.mock.calls();
            let after = calls.iter().skip(before);
            let focused = after.clone().any(|call| matches!(call, Call::Focus { .. }));
            let returned = after
                .clone()
                .any(|call| matches!(call, Call::FocusParent { .. }));
            assert_eq!(
                (focused, returned),
                (focuses_page, returns_to_shell),
                "{name}"
            );
        }
    }
}
