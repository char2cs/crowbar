use panehost::{Multiplicity, PaneKind, PaneLifecycle, PaneRegistry, PaneType};
use protocol::{PaneTypeId, Params};
use store::footer::Mode;

use crate::error::Result;
use crate::panes::surface::content::setting::settings_lookup::SETTINGS;
use crate::panes::surface::kinds::core::core_type::CoreType;

pub(crate) const CHAT: &str = PaneTypeId::CHAT;
pub(crate) const EDITOR: &str = "core.editor";
pub(crate) const CONSOLE: &str = "core.console";
pub(crate) const TERMINAL: &str = "core.terminal";
pub(crate) const PLACEMENT: &str = "placement";
pub(crate) const PICTURE_IN_PICTURE: &str = "pip";
pub(crate) const THREAD_ID: &str = "threadId";
pub(crate) const THREAD_TITLE: &str = "threadTitle";
pub(crate) const AWAITING: &str = "awaiting";
pub(crate) const FOLDER_ID: &str = "folderId";
const PARENT_THREAD_ID: &str = "parentThreadId";
const MODE: &str = "mode";
const SPACE_ID: &str = "spaceId";
const IMPORT: &str = "import";
pub(crate) const BROWSER: &str = browser::BROWSER_PANE_TYPE;

pub(crate) fn chat_type() -> Result<PaneTypeId> {
    Ok(PaneTypeId::new(CHAT)?)
}

pub(crate) fn folder_type() -> Result<PaneTypeId> {
    Ok(PaneTypeId::new(PaneTypeId::FOLDER)?)
}

pub(crate) fn chat_params(thread: &str) -> Result<Params> {
    Ok(Params::default().with(THREAD_ID, thread)?)
}

pub(crate) fn draft_params(draft: &store::DraftThread) -> Result<Params> {
    let params = chat_params(&draft.id)?.with(MODE, draft.mode.as_str())?;
    let params = with_set(params, (SPACE_ID, &draft.space))?;
    let params = with_set(params, (FOLDER_ID, &draft.folder))?;
    with_set(params, (PARENT_THREAD_ID, &draft.parent))
}

pub(crate) fn awaiting_first_message(params: Params) -> Result<Params> {
    Ok(params.with(AWAITING, "first-message")?)
}

pub(crate) fn draft_of(
    space: &str,
    params: &Params,
) -> Option<store::DraftThread> {
    let read = |key| params.get(key).unwrap_or_default().to_owned();
    let mode = match params.get(MODE) {
        Some(IMPORT) => Mode::Import,
        _ => Mode::New,
    };
    Some(store::DraftThread {
        id: params.get(THREAD_ID)?.to_owned(),
        space: space.to_owned(),
        folder: read(FOLDER_ID),
        parent: read(PARENT_THREAD_ID),
        mode,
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

const TYPES: [CoreType; 5] = [
    CoreType {
        id: EDITOR,
        title: "File",
        entry: "editor/index.html",
        kind: PaneKind::Native,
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
        surface: None,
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
        surface: None,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_draft_names_its_folder_parent_thread_and_mode_and_leaves_out_what_it_has_not() {
        let draft = store::DraftThread {
            id: "draft-u1".into(),
            space: "p".into(),
            folder: "f".into(),
            parent: String::new(),
            mode: Mode::Import,
        };
        let params = draft_params(&draft).unwrap();
        let read = |key| params.get(key);
        assert_eq!(
            [
                read("threadId"),
                read("folderId"),
                read("mode"),
                read("spaceId")
            ],
            [Some("draft-u1"), Some("f"), Some("import"), Some("p")]
        );
        assert_eq!(read("parentThreadId"), None, "the home has no parent row");
        assert_eq!(read("workspaceId"), None, "no workspace is named");
        assert_eq!(draft_of("p", &params), Some(draft), "read back whole");
    }

    fn registered() -> PaneRegistry {
        let mut registry = PaneRegistry::default();
        register_core_panes(&mut registry, "chat/index.html").unwrap();
        registry
    }

    const CASES: [(&str, bool); 6] = [
        (CHAT, true),
        (EDITOR, true),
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
