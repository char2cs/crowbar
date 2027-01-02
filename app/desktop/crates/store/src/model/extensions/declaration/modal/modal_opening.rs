use sidebar::Activity;

use crate::extensions::declaration::modal::modal_decl::ModalDecl;
use crate::extensions::declaration::modal::modal_params::{ModalParams, resolve};
use crate::extensions::declaration::modal::modal_params_refused::ModalParamsRefused;
use crate::extensions::declaration::views::entry_view::{EntryView, ROW_SURFACE};
use crate::extensions::invocation::actions::request::action_target::ActionTarget;
use crate::extensions::invocation::actions::row_opening::RowOpening;
use crate::model::live::HostSpec;

#[derive(Debug, Clone, PartialEq)]
pub struct ModalOpening {
    pub host_id: String,
    pub host: Option<String>,
    pub extension: String,
    pub extension_name: String,
    pub action: String,
    pub modal: ModalDecl,
    pub on_close: Option<String>,
    pub when: Option<String>,
    pub params: ModalParams,
    pub space: Option<String>,
    pub holds: bool,
}

impl ModalOpening {
    pub(crate) fn on(
        self,
        host: &HostSpec,
    ) -> Self {
        Self {
            host_id: host.id.clone(),
            host: host.endpoint.as_ref().map(|_| host.name.clone()),
            ..self
        }
    }

    pub(crate) fn declared(
        entries: &[EntryView],
        (extension, action): (&str, &str),
        asked: (&ActionTarget, Activity),
    ) -> Result<Option<Self>, ModalParamsRefused> {
        let Some(entry) = entries.iter().find(|entry| entry.id == extension) else {
            return Ok(None);
        };
        let opens = entry
            .actions
            .iter()
            .filter(|decl| decl.id == action && decl.surface == ROW_SURFACE)
            .filter_map(|decl| decl.opens.as_ref())
            .find(|opens| !opens.modal.is_empty());
        let Some(opens) = opens else {
            return Ok(None);
        };
        let modal = entry.modals.iter().find(|modal| modal.id == opens.modal);
        let modal = modal.ok_or_else(|| ModalParamsRefused::Undeclared(opens.modal.clone()))?;
        Ok(Some(Self {
            host_id: String::new(),
            host: None,
            extension: entry.id.clone(),
            extension_name: Some(entry.name.clone())
                .filter(|name| !name.is_empty())
                .unwrap_or_else(|| entry.id.clone()),
            action: action.to_owned(),
            on_close: named(&opens.on_close),
            when: named(&opens.when),
            params: resolve(modal, asked)?,
            space: asked.0.space.clone(),
            holds: RowOpening::holds(entries, (extension, action)),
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
        r#"{"id":"git.discard","surface":"row","placement":"hover","hold":true,"opens":{"modal":"discard","onClose":"git.discard-done","when":"work-at-risk"}},"#,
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
        found_on(extension, action, None)
    }

    fn found_on(
        extension: &str,
        action: &str,
        endpoint: Option<&str>,
    ) -> Option<ModalOpening> {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let target = ActionTarget {
            folder: Some("f".into()),
            ..ActionTarget::default()
        };
        let host = HostSpec {
            id: "local".into(),
            name: "L".into(),
            endpoint: endpoint.map(str::to_owned),
        };
        ModalOpening::declared(&entries, (extension, action), (&target, Activity::Idle))
            .unwrap()
            .map(|opening| opening.on(&host))
    }

    #[test]
    fn only_a_row_item_whose_opens_names_a_declared_modal_opens_it() {
        let cases = [
            (GIT, DISCARD, true),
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
    fn an_item_whose_modal_is_not_declared_is_refused_and_never_sent() {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let refused = ModalOpening::declared(
            &entries,
            (GIT, "git.remove"),
            (&ActionTarget::default(), Activity::Idle),
        );
        assert_eq!(
            refused,
            Err(ModalParamsRefused::Undeclared("missing".into()))
        );
    }

    #[test]
    fn the_opening_carries_its_close_action_condition_and_ids() {
        let opening = found(GIT, DISCARD).unwrap();
        assert_eq!(opening.extension_name, "Git");
        assert!(opening.holds);
        assert_eq!(opening.on_close.as_deref(), Some("git.discard-done"));
        assert_eq!(opening.when.as_deref(), Some("work-at-risk"));
        assert_eq!(opening.params, [("folder".to_owned(), "f".to_owned())]);
    }

    #[test]
    fn only_a_remote_engine_names_its_host() {
        let cases = [(None, None), (Some("https://devbox"), Some("L"))];
        for (endpoint, named) in cases {
            let opening = found_on(GIT, DISCARD, endpoint).unwrap();
            assert_eq!(opening.host.as_deref(), named, "{endpoint:?}");
            assert_eq!(opening.host_id, "local");
        }
    }
}
