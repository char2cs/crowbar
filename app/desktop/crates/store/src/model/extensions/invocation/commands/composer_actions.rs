use std::collections::BTreeMap;

use protocol::{CommandId, ComposerAction, Contribution, DisplayText, ExtensionId, SlotItems};
use slotview::ActionState;

use crate::extensions::declaration::declared::command::action_decl::ActionDecl;
use crate::extensions::declaration::views::entry_view::EntryView;

pub(crate) const SURFACE: &str = "composer.actions";

const STATED: &str = "stated";

pub(crate) fn resolve(
    entries: &[EntryView],
    pushed: &SlotItems<Vec<ActionState>>,
) -> SlotItems<ComposerAction> {
    let shown = entries.iter().filter_map(|entry| of_entry(entry, pushed));
    SlotItems(shown.flatten().collect())
}

fn of_entry(
    entry: &EntryView,
    pushed: &SlotItems<Vec<ActionState>>,
) -> Option<Vec<Contribution<ComposerAction>>> {
    let extension_id = ExtensionId::new(&entry.id).ok()?;
    let own = pushed
        .0
        .iter()
        .filter(|states| states.extension_id == extension_id);
    let states: Vec<&ActionState> = own.flat_map(|states| states.item.iter()).collect();
    let declared = entry.actions.iter().filter(|decl| decl.surface == SURFACE);
    let shown = declared.filter_map(|decl| contribution(&extension_id, decl, &states));
    Some(shown.collect())
}

fn contribution(
    extension_id: &ExtensionId,
    decl: &ActionDecl,
    states: &[&ActionState],
) -> Option<Contribution<ComposerAction>> {
    let state = states.iter().find(|state| state.id == decl.id).copied();
    if state.is_none() && decl.on == STATED {
        return None;
    }
    Some(Contribution {
        extension_id: extension_id.clone(),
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

    fn action(
        id: &str,
        surface: &str,
        on: &str,
        label: &str,
    ) -> Value {
        json!({"id": id, "surface": surface, "placement": "menu", "on": on, "label": label})
    }

    fn entries() -> Vec<EntryView> {
        let new = action("draw.new", "composer.actions", "always", "New drawing");
        let clear = action("draw.clear", "composer.actions", "stated", "Clear");
        let row = action("draw.row", "row", "always", "Row");
        let bad = action("bad id", "composer.actions", "always", "Bad");
        let mut new = new;
        new["icon"] = json!("pencil");
        new["tooltip"] = json!("Sketch");
        let actions = json!([new, clear, row, bad]);
        let declared = json!([{"id": "draw", "name": "Draw", "actions": actions}]);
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
        let again = json!({"id": "draw.new", "enabled": false, "checked": true,
            "label": "Draw again", "params": [["kind", "sketch"]]});
        let states = json!([again, {"id": "draw.clear"}]);
        let params = json!({"kind": "sketch"});
        let new = json!({"extensionId": "draw", "id": "draw.new", "label": "Draw again",
            "icon": "pencil", "tooltip": "Sketch", "enabled": false, "checked": true,
            "params": params});
        let clear = json!({"extensionId": "draw", "id": "draw.clear", "label": "Clear",
            "enabled": true});
        let expected = json!([new, clear]);
        assert_eq!(seen(&states), expected);
    }
}
