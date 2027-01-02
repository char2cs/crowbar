use std::collections::BTreeMap;

use layout::PaneInstance;
use protocol::{
    EventName, Lifecycle, PaneId, PaneState, PaneTypeId, Params, RequestId, ShellFrame,
    VisibleHeight, WindowHeader,
};
use webview::Bounds;

use crate::catalog::{PaneKind, Surface};
use crate::pane_host::lifecycle::keeps::Keeps;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::lifecycle::phase::stage::Stage;
use crate::pane_host::page::ipc::extension_event::ExtensionEvent;
use crate::pane_host::page::picture::freeze::Freeze;
use crate::pane_host::reconcile::{Ground, VisiblePane};
use crate::pane_host::slot::Id;

#[derive(Debug)]
pub(crate) struct PaneRuntime {
    pub(crate) type_id: PaneTypeId,
    pub(crate) kind: PaneKind,
    pub(crate) phase: PanePhase,
    pub(crate) slot: Option<Id>,
    pub(crate) stage: Stage,
    pub(crate) surface: Option<Surface>,
    pub(crate) last_shown: u64,
    pub(crate) freeze: Freeze,
    pub(crate) shown_at: Option<VisiblePane>,
    pub(crate) hole: Option<Bounds>,
    pub(crate) told_height: Option<VisibleHeight>,
    pub(crate) discard_state: bool,
    pub(crate) violations: u32,
    pub(crate) page_params: Option<Params>,
    pub(crate) subscriptions: BTreeMap<RequestId, EventName>,
    pub(crate) keeps: Keeps,
}

impl PaneRuntime {
    pub(crate) fn new(type_id: PaneTypeId) -> Self {
        Self {
            type_id,
            kind: PaneKind::Web,
            phase: PanePhase::Parked,
            slot: None,
            stage: Stage::Hidden,
            surface: None,
            last_shown: 0,
            freeze: Freeze::Live,
            shown_at: None,
            hole: None,
            told_height: None,
            discard_state: false,
            violations: 0,
            page_params: None,
            subscriptions: BTreeMap::new(),
            keeps: Keeps::Content,
        }
    }

    pub(crate) fn lifecycle_frame(
        &mut self,
        pane: &PaneId,
        event: Lifecycle,
        instance: Option<&PaneInstance>,
    ) -> ShellFrame {
        self.page_params = instance.map(|instance| instance.params.clone());
        let params = self.page_params.clone().unwrap_or_default();
        let state = match (event, self.discard_state, instance) {
            (Lifecycle::Mount, true, _) | (_, _, None) => PaneState::default(),
            (_, _, Some(instance)) => instance.state.clone(),
        };
        ShellFrame::Lifecycle {
            pane_id: pane.clone(),
            event,
            params,
            state,
        }
    }

    pub(crate) fn is_behind(
        &self,
        instance: Option<&PaneInstance>,
    ) -> bool {
        self.is_mounted() && self.page_params.as_ref() != instance.map(|found| &found.params)
    }

    pub(crate) fn listens(
        &self,
        event: &ExtensionEvent,
    ) -> bool {
        let own = self.type_id.extension().as_ref() == Some(&event.extension_id);
        own && self.awaits(&event.name) && self.slot.is_some()
    }

    pub(crate) fn awaits(
        &self,
        event: &EventName,
    ) -> bool {
        self.subscriptions.values().any(|name| name == event)
    }

    pub(crate) fn reveal(&mut self) {
        if self.stage == Stage::Hidden {
            self.stage = Stage::Shown;
        }
    }

    pub(crate) fn is_visible(&self) -> bool {
        self.stage != Stage::Hidden
    }

    pub(crate) fn header(&self) -> WindowHeader {
        let shown = self.shown_at.as_ref();
        shown.map_or_else(WindowHeader::default, |at| at.header)
    }

    pub(crate) fn ground(&self) -> Ground {
        let shown = self.shown_at.as_ref();
        shown.map_or_default(|at| at.ground)
    }

    pub(crate) fn is_mounted(&self) -> bool {
        self.phase == PanePhase::Mounted
    }

    pub(crate) fn hears(&self) -> bool {
        let waits = self.keeps == Keeps::AnEmptyPage && self.phase == PanePhase::Empty;
        waits || self.is_mounted()
    }

    pub(crate) fn detach(&mut self) {
        self.slot = None;
        self.stage = Stage::Hidden;
        self.phase = PanePhase::Parked;
        self.page_params = None;
        self.subscriptions.clear();
        self.freeze = Freeze::Live;
        self.shown_at = None;
    }
}

#[cfg(test)]
mod tests {
    use protocol::Params;
    use serde_json::json;

    use super::*;

    fn pane() -> PaneId {
        PaneId::new("p1").unwrap()
    }

    fn instance() -> PaneInstance {
        PaneInstance {
            pane_id: pane(),
            type_id: PaneTypeId::new("core.chat").unwrap(),
            params: Params::default().with("threadId", "t").unwrap(),
            state: PaneState::new(json!({"scroll": 3})).unwrap(),
        }
    }

    fn runtime() -> PaneRuntime {
        PaneRuntime::new(PaneTypeId::new("core.chat").unwrap())
    }

    fn frame_state(
        runtime: &mut PaneRuntime,
        event: Lifecycle,
    ) -> PaneState {
        let ShellFrame::Lifecycle { state, .. } =
            runtime.lifecycle_frame(&pane(), event, Some(&instance()))
        else {
            panic!("not a lifecycle frame");
        };
        state
    }

    #[test]
    fn mount_carries_params_and_state_from_the_model() {
        let frame = runtime().lifecycle_frame(&pane(), Lifecycle::Mount, Some(&instance()));
        let ShellFrame::Lifecycle {
            pane_id,
            event,
            params,
            state,
        } = frame
        else {
            panic!("not a lifecycle frame");
        };
        assert_eq!(
            (pane_id.as_str(), event),
            ("p1", Lifecycle::Mount),
            "identity"
        );
        assert_eq!(params.get("threadId"), Some("t"), "params");
        assert_eq!(state.as_value(), &json!({"scroll": 3}), "state");
    }

    type Case = (&'static str, Lifecycle, bool, bool);

    const CASES: &[Case] = &[
        (
            "mount carries the model state",
            Lifecycle::Mount,
            false,
            true,
        ),
        (
            "mount after a discard is empty",
            Lifecycle::Mount,
            true,
            false,
        ),
        (
            "destroy keeps the state after a discard",
            Lifecycle::Destroy,
            true,
            true,
        ),
        ("park keeps the state", Lifecycle::Park, false, true),
    ];

    #[test]
    fn a_discarded_state_is_mounted_empty_but_other_events_keep_it() {
        for (name, event, discard, keeps_state) in CASES {
            let mut runtime = runtime();
            runtime.discard_state = *discard;
            let carried = frame_state(&mut runtime, *event) != PaneState::default();
            assert_eq!(carried, *keeps_state, "{name}");
        }
    }

    #[test]
    fn a_pane_the_model_no_longer_has_gets_an_empty_frame() {
        let frame = runtime().lifecycle_frame(&pane(), Lifecycle::Destroy, None);
        let ShellFrame::Lifecycle { params, state, .. } = frame else {
            panic!("not a lifecycle frame");
        };
        assert_eq!(
            (params, state),
            (Params::default(), PaneState::default()),
            "empty"
        );
    }

    #[test]
    fn detach_returns_the_pane_to_parked() {
        let mut runtime = runtime();
        runtime.phase = PanePhase::Mounted;
        runtime.slot = Some(Id(1));
        runtime.stage = Stage::Active;
        assert!(runtime.is_mounted(), "mounted");
        runtime.detach();
        assert_eq!(
            (runtime.slot, runtime.stage, runtime.phase.clone()),
            (None, Stage::Hidden, PanePhase::Parked),
            "reset"
        );
    }
}
