use crate::extensions::action_target::ActionTarget;
use crate::extensions::entry_view::EntryView;
use crate::extensions::modal_decl::ModalDecl;
use crate::extensions::modal_params::{ModalParams, resolve};
use crate::extensions::modal_params_refused::ModalParamsRefused;

#[derive(Debug, Clone, PartialEq)]
pub struct ModalOpening {
    pub extension: String,
    pub extension_name: String,
    pub action: String,
    pub modal: ModalDecl,
    pub on_close: Option<String>,
    pub when: Option<String>,
    pub params: ModalParams,
}

impl ModalOpening {
    pub(crate) fn declared(
        entries: &[EntryView],
        (extension, action): (&str, &str),
        target: &ActionTarget,
    ) -> Result<Option<Self>, ModalParamsRefused> {
        let Some(entry) = entries.iter().find(|entry| entry.id == extension) else {
            return Ok(None);
        };
        let opens = entry
            .actions
            .iter()
            .filter(|decl| decl.id == action && decl.surface == "row")
            .filter_map(|decl| decl.opens.as_ref())
            .find(|opens| !opens.modal.is_empty());
        let Some(opens) = opens else {
            return Ok(None);
        };
        let Some(modal) = entry.modals.iter().find(|modal| modal.id == opens.modal) else {
            return Ok(None);
        };
        Ok(Some(Self {
            extension: entry.id.clone(),
            extension_name: Some(entry.name.clone())
                .filter(|name| !name.is_empty())
                .unwrap_or_else(|| entry.id.clone()),
            action: action.to_owned(),
            on_close: named(&opens.on_close),
            when: named(&opens.when),
            params: resolve(modal, target)?,
            modal: modal.clone(),
        }))
    }
}

fn named(text: &str) -> Option<String> {
    Some(text)
        .filter(|text| !text.is_empty())
        .map(str::to_owned)
}

#[cfg(test)]
mod tests {
    use super::*;

    const ENTRIES: &str = concat!(
        r#"[{"id":"git","name":"Git","modals":[{"id":"discard","title":"Discard","entry":"ui/discard.html","size":"small","params":["folder"]}],"#,
        r#""actions":["#,
        r#"{"id":"git.discard","surface":"row","placement":"hover","opens":{"modal":"discard","onClose":"git.discard-done","when":"work-at-risk"}},"#,
        r#"{"id":"git.remove","surface":"row","placement":"menu","opens":{"modal":"missing"}},"#,
        r#"{"id":"git.import","surface":"row","placement":"hover","opens":{"newThread":{"mode":"import"}}},"#,
        r#"{"id":"git.space","surface":"space","placement":"menu","opens":{"modal":"discard"}},"#,
        r#"{"id":"git.plain","surface":"row","placement":"hover"}"#,
        r#"]}]"#,
    );

    const GIT: &str = "git";
    const DISCARD: &str = "git.discard";

    fn found(
        extension: &str,
        action: &str,
    ) -> Option<ModalOpening> {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let target = ActionTarget {
            folder: Some("f".into()),
            ..ActionTarget::default()
        };
        ModalOpening::declared(&entries, (extension, action), &target).unwrap()
    }

    #[test]
    fn only_a_row_item_whose_opens_names_a_declared_modal_opens_it() {
        let cases = [
            (GIT, DISCARD, true),
            (GIT, "git.remove", false),
            (GIT, "git.import", false),
            (GIT, "git.space", false),
            (GIT, "git.plain", false),
            (GIT, "git.unknown", false),
            ("other", DISCARD, false),
        ];
        for (extension, action, opens) in cases {
            assert_eq!(found(extension, action).is_some(), opens, "{action}");
        }
    }

    #[test]
    fn the_opening_carries_its_close_action_condition_and_ids() {
        let opening = found(GIT, DISCARD).unwrap();
        assert_eq!(opening.extension_name, "Git");
        assert_eq!(opening.on_close.as_deref(), Some("git.discard-done"));
        assert_eq!(opening.when.as_deref(), Some("work-at-risk"));
        assert_eq!(opening.params, [("folderId".to_owned(), "f".to_owned())]);
    }
}
