use layout::{Layout, PaneInstance, TERMINAL, Tab};
use protocol::{PaneId, PaneState, PaneTypeId};

const DEFAULT_LABEL: &str = "Terminal";
const BUFFER_NAME_KEY: &str = "name";

pub const TERMINAL_NAME: &str = "title";
pub const TERMINAL_SESSION: &str = "sessionId";

pub fn opened_state(
    type_id: &PaneTypeId,
    state: &PaneState,
    layout: &Layout,
) -> PaneState {
    if type_id.as_str() != TERMINAL {
        return state.clone();
    }
    let mut fields = state.as_value().as_object().cloned().unwrap_or_default();
    if fields.contains_key(BUFFER_NAME_KEY) {
        return state.clone();
    }
    let number = terminals_in(layout).len() + 1;
    let name = format!("{DEFAULT_LABEL} {number}");
    fields.insert(BUFFER_NAME_KEY.to_owned(), serde_json::Value::from(name));
    PaneState::new(serde_json::Value::Object(fields)).unwrap_or_else(|_| state.clone())
}

pub fn without_session(instance: &PaneInstance) -> Option<PaneState> {
    if instance.type_id.as_str() != TERMINAL {
        return None;
    }
    let mut fields = instance.state.as_value().as_object()?.clone();
    fields.remove(TERMINAL_SESSION)?;
    PaneState::new(serde_json::Value::Object(fields)).ok()
}

pub fn with_session(
    instance: &PaneInstance,
    session: &str,
) -> Option<PaneState> {
    let mut fields = instance
        .state
        .as_value()
        .as_object()
        .cloned()
        .unwrap_or_default();
    fields.insert(
        TERMINAL_SESSION.to_owned(),
        serde_json::Value::from(session),
    );
    PaneState::new(serde_json::Value::Object(fields)).ok()
}

pub fn terminals_in(layout: &Layout) -> Vec<(PaneId, &PaneInstance)> {
    let terminal = |pane: PaneId| {
        let instance = layout.pane(&pane)?;
        (instance.type_id.as_str() == TERMINAL).then_some((pane, instance))
    };
    layout
        .tabs()
        .iter()
        .flat_map(Tab::pane_ids)
        .filter_map(terminal)
        .collect()
}

pub fn terminal_label(instance: &PaneInstance) -> String {
    let state = instance.state.as_value();
    let text = |key: &str| state.get(key).and_then(serde_json::Value::as_str);
    let named = text(TERMINAL_NAME).filter(|name| !name.is_empty());
    let folder = text("directory").and_then(|path| path.rsplit('/').find(|part| !part.is_empty()));
    let opened_as = text(BUFFER_NAME_KEY);
    named
        .or(folder)
        .or(opened_as)
        .unwrap_or(DEFAULT_LABEL)
        .to_owned()
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::panehost::fake::terminal_layout;

    fn terminal(state: &serde_json::Value) -> PaneInstance {
        let layout = terminal_layout(Some("c1")).unwrap();
        let (_, instance) = terminals_in(&layout)[0].clone();
        let state = PaneState::new(state.clone()).unwrap();
        PaneInstance {
            state,
            ..instance.clone()
        }
    }

    #[test]
    fn a_terminal_is_called_by_its_title_then_its_folder_then_its_number() {
        let cases = [
            (json!({"title": "build", "directory": "/src/app"}), "build"),
            (json!({"title": "", "directory": "/src/app/"}), "app"),
            (json!({"name": "Terminal 2"}), "Terminal 2"),
            (json!({}), "Terminal"),
        ];
        for (state, expected) in cases {
            assert_eq!(terminal_label(&terminal(&state)), expected, "{state}");
        }
    }

    #[test]
    fn a_new_terminal_gets_the_next_number_and_a_forgotten_session_leaves_the_rest() {
        let layout = terminal_layout(Some("c1")).unwrap();
        let kind = PaneTypeId::new(TERMINAL).unwrap();
        let opened = opened_state(&kind, &PaneState::default(), &layout);
        assert_eq!(opened.as_value(), &json!({"name": "Terminal 2"}));
        let bound = terminal(&json!({"name": "Terminal 1", "sessionId": "s1"}));
        let left = without_session(&bound).unwrap();
        assert_eq!(left.as_value(), &json!({"name": "Terminal 1"}));
        assert!(without_session(&terminal(&json!({}))).is_none());
        let again = PaneInstance {
            state: left,
            ..bound.clone()
        };
        assert_eq!(with_session(&again, "s1"), Some(bound.state));
    }
}
