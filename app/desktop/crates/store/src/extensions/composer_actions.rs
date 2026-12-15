use std::collections::BTreeMap;

use protocol::{CommandId, ComposerAction, Contribution, DisplayText, ExtensionId, SlotItems};
use slotview::ActionState;

use crate::extensions::action_decl::ActionDecl;
use crate::extensions::entry_view::EntryView;

pub(crate) const SURFACE: &str = "composer.actions";

const STATED: &str = "stated";

pub(crate) fn resolve(
    entries: &[EntryView],
    pushed: &SlotItems<Vec<ActionState>>,
) -> SlotItems<ComposerAction> {
    let shown = entries.iter().flat_map(|entry| {
        let own = pushed
            .0
            .iter()
            .filter(|states| states.extension_id.as_str() == entry.id)
            .flat_map(|states| states.item.iter());
        let states: Vec<&ActionState> = own.collect();
        let declared = entry.actions.iter().filter(|decl| decl.surface == SURFACE);
        declared
            .filter_map(|decl| contribution(entry, decl, &states))
            .collect::<Vec<_>>()
    });
    SlotItems(shown.collect())
}

fn contribution(
    entry: &EntryView,
    decl: &ActionDecl,
    states: &[&ActionState],
) -> Option<Contribution<ComposerAction>> {
    let state = states.iter().find(|state| state.id == decl.id).copied();
    if state.is_none() && decl.on == STATED {
        return None;
    }
    Some(Contribution {
        extension_id: ExtensionId::new(&entry.id).ok()?,
        item: action_of(decl, state)?,
    })
}

fn action_of(
    decl: &ActionDecl,
    state: Option<&ActionState>,
) -> Option<ComposerAction> {
    let label = state
        .map(|state| state.label.as_str())
        .filter(|label| !label.is_empty())
        .unwrap_or(&decl.label);
    let tooltip = state
        .and_then(|state| state.tooltip.as_deref())
        .unwrap_or(&decl.tooltip);
    let params: BTreeMap<String, String> = state
        .into_iter()
        .flat_map(|state| state.params.iter().cloned())
        .collect();
    Some(ComposerAction {
        id: CommandId::new(&decl.id).ok()?,
        label: DisplayText::new(label).ok()?,
        icon: text_of(&decl.icon),
        tooltip: text_of(tooltip),
        enabled: state.is_none_or(|state| state.enabled),
        checked: state.and_then(|state| state.checked),
        params,
    })
}

fn text_of(text: &str) -> Option<DisplayText> {
    Some(text).filter(|text| !text.is_empty())?;
    DisplayText::new(text).ok()
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

    use super::*;

    fn entries() -> Vec<EntryView> {
        let declared = json!([
            {"id": "draw", "name": "Draw", "actions": [
                {"id": "draw.new", "surface": "composer.actions", "placement": "menu", "on": "always",
                 "label": "New drawing", "icon": "pencil", "tooltip": "Sketch"},
                {"id": "draw.clear", "surface": "composer.actions", "placement": "menu", "on": "stated",
                 "label": "Clear"},
                {"id": "draw.row", "surface": "row", "placement": "menu", "on": "always", "label": "Row"},
                {"id": "bad id", "surface": "composer.actions", "placement": "menu", "on": "always",
                 "label": "Bad"}
            ]}
        ]);
        serde_json::from_value(declared).unwrap_or_default()
    }

    fn pushed(states: &Value) -> SlotItems<Vec<ActionState>> {
        let states: Vec<ActionState> =
            ActionState::read_all(&states.to_string()).unwrap_or_default();
        SlotItems(vec![Contribution {
            extension_id: ExtensionId::new("draw").unwrap(),
            item: states,
        }])
    }

    fn seen(states: &Value) -> Value {
        serde_json::to_value(resolve(&entries(), &pushed(states))).unwrap()
    }

    #[test]
    fn a_declared_action_shows_with_defaults_and_a_stated_one_waits_for_its_state() {
        let expected = json!([{
            "extensionId": "draw", "id": "draw.new", "label": "New drawing", "icon": "pencil",
            "tooltip": "Sketch", "enabled": true
        }]);
        assert_eq!(seen(&json!([])), expected);
    }

    #[test]
    fn a_pushed_state_sets_enabled_checked_label_and_params() {
        let states = json!([
            {"id": "draw.new", "enabled": false, "checked": true, "label": "Draw again",
             "params": [["kind", "sketch"]]},
            {"id": "draw.clear"}
        ]);
        let expected = json!([
            {"extensionId": "draw", "id": "draw.new", "label": "Draw again", "icon": "pencil",
             "tooltip": "Sketch", "enabled": false, "checked": true, "params": {"kind": "sketch"}},
            {"extensionId": "draw", "id": "draw.clear", "label": "Clear", "enabled": true}
        ]);
        assert_eq!(seen(&states), expected);
    }
}
