use serde_json::{Value, json};
use slotview::Action;

use crate::extensions::declaration::declared::command::action_decl::ActionDecl;
use crate::extensions::declaration::views::entry_view::EntryView;

const ROW_SURFACE: &str = "row";

pub(crate) fn declared(entries: &[EntryView]) -> Vec<Action> {
    declared_where(entries, |_| true)
}

pub(crate) fn retries(entries: &[EntryView]) -> Vec<Action> {
    declared_where(entries, |decl| decl.retry)
}

fn declared_where(
    entries: &[EntryView],
    wanted: fn(&ActionDecl) -> bool,
) -> Vec<Action> {
    entries
        .iter()
        .flat_map(|entry| {
            entry
                .actions
                .iter()
                .filter(|decl| decl.surface == ROW_SURFACE && wanted(decl))
                .filter_map(|decl| action_of(decl, entry))
        })
        .collect()
}

fn action_of(
    decl: &ActionDecl,
    entry: &EntryView,
) -> Option<Action> {
    let declared = json!({
        "id": decl.id,
        "placement": decl.placement,
        "on": decl.on,
        "label": decl.label,
        "icon": non_empty(&decl.icon),
        "tooltip": non_empty(&decl.tooltip),
        "order": non_empty(&decl.order),
        "parent": non_empty(&decl.parent),
        "confirm": decl.confirm.as_ref().map(confirm_of),
    });
    let action: Action = serde_json::from_value(declared).ok()?;
    Some(action.of_extension(&entry.id, display_name(entry)))
}

fn confirm_of(
    confirm: &crate::extensions::declaration::declared::command::confirm_decl::ConfirmDecl
) -> Value {
    json!({
        "title": confirm.title,
        "body": confirm.body,
        "confirmLabel": confirm.confirm_label,
        "destructive": confirm.destructive,
    })
}

fn display_name(entry: &EntryView) -> &str {
    Some(entry.name.as_str())
        .filter(|name| !name.is_empty())
        .unwrap_or(&entry.id)
}

fn non_empty(text: &str) -> Option<&str> {
    Some(text).filter(|text| !text.is_empty())
}

#[cfg(test)]
mod tests {
    use super::*;

    const ENTRIES: &str = r#"[
        {"id":"git","name":"Git","actions":[
            {"id":"git.detach","surface":"row","placement":"hover","on":"stated","label":"Detach","icon":"link-break",
             "confirm":{"title":"Detach to manage {branch}","confirmLabel":"Detach"}},
            {"id":"git.import","surface":"row","placement":"hover","on":"owned","label":"Import"},
            {"id":"git.lock","surface":"row","placement":"menu","on":"stated","label":"Lock","parent":"more"},
            {"id":"git.space","surface":"space","placement":"menu","on":"always","label":"Import a Repo"},
            {"id":"git.bad","surface":"row","placement":"toolbar","on":"always","label":"Bad"}
        ]},
        {"id":"flow","actions":[{"id":"flow.run","surface":"row","placement":"hover","on":"always","label":"Run","retry":true}]}
    ]"#;

    fn entries() -> Vec<EntryView> {
        serde_json::from_str(ENTRIES).unwrap_or_default()
    }

    #[test]
    fn only_valid_row_items_are_declared_in_manifest_order_naming_their_extension() {
        let shown: Vec<(String, String, String)> = declared(&entries())
            .into_iter()
            .map(|action| (action.id, action.extension, action.extension_name))
            .collect();
        let expected = [
            ("git.detach", "git", "Git"),
            ("git.import", "git", "Git"),
            ("git.lock", "git", "Git"),
            ("flow.run", "flow", "flow"),
        ];
        let expected: Vec<(String, String, String)> = expected
            .iter()
            .map(|(id, owner, name)| ((*id).to_owned(), (*owner).to_owned(), (*name).to_owned()))
            .collect();
        assert_eq!(shown, expected);
    }

    #[test]
    fn only_the_row_items_declared_as_retry_are_the_retries() {
        let retried: Vec<String> = retries(&entries())
            .into_iter()
            .map(|action| action.id)
            .collect();
        assert_eq!(retried, ["flow.run"]);
    }

    #[test]
    fn a_declared_item_keeps_its_icon_parent_and_confirm() {
        let all = declared(&entries());
        let detach = all.iter().find(|action| action.id == "git.detach");
        let lock = all.iter().find(|action| action.id == "git.lock");
        assert_eq!(
            detach.and_then(|action| action.icon.as_deref()),
            Some("link-break")
        );
        assert_eq!(
            detach
                .and_then(|action| action.confirm.as_ref())
                .map(|confirm| confirm.confirm_label.as_str()),
            Some("Detach")
        );
        assert_eq!(
            lock.and_then(|action| action.parent.as_deref()),
            Some("more")
        );
    }
}
