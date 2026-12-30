use layout::Command;
use protocol::PaneState;

use crate::pane_host::slot::HostEvent;

impl HostEvent {
    #[must_use]
    pub fn layout_change(&self) -> Option<Command> {
        match self {
            Self::StateChanged { pane, state } => Some(Command::SetPaneState {
                pane: pane.clone(),
                state: state.clone(),
            }),
            Self::ParamsChanged { pane, params } => Some(Command::SetPaneParams {
                pane: pane.clone(),
                params: params.clone(),
            }),
            Self::StateDiscarded { pane } => Some(Command::SetPaneState {
                pane: pane.clone(),
                state: PaneState::default(),
            }),
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, PaneTitle, Params};
    use serde_json::json;

    use super::*;

    #[test]
    fn a_page_s_state_and_params_change_its_pane_and_nothing_else_does() {
        let pane = PaneId::new("p").unwrap();
        let state = PaneState::new(json!({"k": 1})).unwrap();
        let params = Params::default().with("threadId", "c1").unwrap();
        let title = PaneTitle::new("t").unwrap();
        let set_state = |state| Command::SetPaneState {
            pane: pane.clone(),
            state,
        };
        let set_params = Command::SetPaneParams {
            pane: pane.clone(),
            params: params.clone(),
        };
        let at = || pane.clone();
        let cases = [
            (
                HostEvent::StateChanged {
                    pane: at(),
                    state: state.clone(),
                },
                Some(set_state(state)),
            ),
            (
                HostEvent::StateDiscarded { pane: at() },
                Some(set_state(PaneState::default())),
            ),
            (
                HostEvent::ParamsChanged { pane: at(), params },
                Some(set_params),
            ),
            (HostEvent::TitleChanged { pane: at(), title }, None),
        ];
        for (event, expected) in cases {
            assert_eq!(event.layout_change(), expected, "{event:?}");
        }
    }
}
