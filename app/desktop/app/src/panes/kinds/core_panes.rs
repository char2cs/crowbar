use panehost::{Multiplicity, PaneKind, PaneLifecycle, PaneRegistry, PaneType};
use protocol::{PaneTypeId, Params};

use crate::error::Result;
use crate::panes::content::settings_panes::SETTINGS;
use crate::panes::kinds::core_type::CoreType;

pub(crate) const CHAT: &str = PaneTypeId::CHAT;
pub(crate) const EDITOR: &str = "core.editor";
pub(crate) const REVIEW: &str = "core.review";
pub(crate) const CONSOLE: &str = "core.console";
pub(crate) const TERMINAL: &str = "core.terminal";
pub(crate) const PLACEMENT: &str = "placement";
pub(crate) const PICTURE_IN_PICTURE: &str = "pip";
pub(crate) const THREAD_ID: &str = "threadId";
pub(crate) const AWAITING: &str = "awaiting";
pub(crate) const BROWSER: &str = browser::BROWSER_PANE_TYPE;

pub(crate) fn chat_type() -> Result<PaneTypeId> {
    Ok(PaneTypeId::new(CHAT)?)
}

pub(crate) fn chat_params(thread: &str) -> Result<Params> {
    Ok(Params::default().with(THREAD_ID, thread)?)
}

pub(crate) fn draft_params(draft: &store::DraftThread) -> Result<Params> {
    let params = chat_params(&draft.id)?
        .with("workspaceId", &draft.workspace)?
        .with("projectId", &draft.project)?;
    let params = with_set(params, ("repoId", &draft.repo))?;
    with_set(params, ("parentId", &draft.parent))
}

pub(crate) fn awaiting_first_message(params: Params) -> Result<Params> {
    Ok(params.with(AWAITING, "first-message")?)
}

pub(crate) fn draft_of(params: &Params) -> Option<store::DraftThread> {
    let read = |key| params.get(key).unwrap_or_default().to_owned();
    Some(store::DraftThread {
        id: params.get(THREAD_ID)?.to_owned(),
        project: read("projectId"),
        repo: read("repoId"),
        workspace: read("workspaceId"),
        parent: read("parentId"),
    })
}

fn with_set(
    params: Params,
    (key, value): (&str, &str),
) -> Result<Params> {
    if value.is_empty() {
        return Ok(params);
    }
    Ok(params.with(key, value)?)
}

const TYPES: [CoreType; 6] = [
    CoreType {
        id: EDITOR,
        title: "File",
        entry: "editor/index.html",
        kind: PaneKind::Native,
        lifecycle: PaneLifecycle::Parkable,
        multiplicity: Multiplicity::PerParams,
    },
    CoreType {
        id: REVIEW,
        title: "Review",
        entry: "review/index.html",
        kind: PaneKind::Web,
        lifecycle: PaneLifecycle::Parkable,
        multiplicity: Multiplicity::PerParams,
    },
    CoreType {
        id: CONSOLE,
        title: "Console",
        entry: "console/index.html",
        kind: PaneKind::Web,
        lifecycle: PaneLifecycle::KeepAlive,
        multiplicity: Multiplicity::Single,
    },
    CoreType {
        id: TERMINAL,
        title: "Terminal",
        entry: "",
        kind: PaneKind::Native,
        lifecycle: PaneLifecycle::KeepAlive,
        multiplicity: Multiplicity::Many,
    },
    CoreType {
        id: BROWSER,
        title: "Browser",
        entry: "",
        kind: PaneKind::Web,
        lifecycle: PaneLifecycle::KeepAlive,
        multiplicity: Multiplicity::Many,
    },
    CoreType {
        id: SETTINGS,
        title: "Settings",
        entry: "",
        kind: PaneKind::Native,
        lifecycle: PaneLifecycle::Parkable,
        multiplicity: Multiplicity::PerParams,
    },
];

pub(crate) fn register_core_panes(
    registry: &mut PaneRegistry,
    chat_entry: &str,
) -> Result<()> {
    registry.register(PaneType {
        id: chat_type()?,
        title: "Chat".into(),
        entry: chat_entry.into(),
        kind: PaneKind::Web,
        lifecycle: PaneLifecycle::KeepAlive,
        multiplicity: Multiplicity::PerParams,
    })?;
    for spec in TYPES {
        registry.register(pane_type(&spec)?)?;
    }
    Ok(())
}

fn pane_type(spec: &CoreType) -> Result<PaneType> {
    Ok(PaneType {
        id: PaneTypeId::new(spec.id)?,
        title: spec.title.into(),
        entry: spec.entry.into(),
        kind: spec.kind,
        lifecycle: spec.lifecycle,
        multiplicity: spec.multiplicity,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_draft_names_its_workspace_scope_and_leaves_out_what_it_has_not() {
        let draft = store::DraftThread {
            id: "draft-u1".into(),
            project: "p".into(),
            repo: "r".into(),
            workspace: "w".into(),
            parent: String::new(),
        };
        let params = draft_params(&draft).unwrap();
        let read = |key| params.get(key);
        assert_eq!(
            [
                read("threadId"),
                read("projectId"),
                read("repoId"),
                read("workspaceId")
            ],
            [Some("draft-u1"), Some("p"), Some("r"), Some("w")]
        );
        assert_eq!(read("parentId"), None, "the home has no parent row");
        assert_eq!(draft_of(&params), Some(draft), "read back whole");
    }

    fn registered() -> PaneRegistry {
        let mut registry = PaneRegistry::default();
        register_core_panes(&mut registry, "chat/index.html").unwrap();
        registry
    }

    const CASES: [(&str, bool); 7] = [
        (CHAT, true),
        (EDITOR, true),
        (REVIEW, true),
        (CONSOLE, true),
        (TERMINAL, false),
        (BROWSER, false),
        (SETTINGS, false),
    ];

    #[test]
    fn every_core_type_is_registered_and_only_ones_with_a_page_have_an_entry() {
        let registry = registered();
        for (id, bundled) in CASES {
            let pane_type = registry.get(&PaneTypeId::new(id).unwrap()).unwrap();
            assert_eq!(!pane_type.entry.is_empty(), bundled, "{id}");
        }
    }

    #[test]
    fn a_chat_stays_mounted_when_it_is_not_showing() {
        let registry = registered();
        let chat = registry.get(&chat_type().unwrap()).unwrap();
        assert_eq!(chat.lifecycle, PaneLifecycle::KeepAlive, "never parked");
    }

    #[test]
    fn a_second_registration_is_refused() {
        let mut registry = registered();
        assert!(register_core_panes(&mut registry, "chat/index.html").is_err());
    }

    #[test]
    fn a_chat_is_identified_by_its_thread() {
        let params = chat_params("t1").unwrap();
        assert_eq!(params.get("threadId"), Some("t1"), "thread id");
    }
}
