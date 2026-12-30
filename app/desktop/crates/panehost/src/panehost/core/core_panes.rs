use browser::BROWSER_PANE_TYPE;
use layout::{CONSOLE, EDITOR, TERMINAL, THREAD_ID};
use protocol::{PaneTypeId, Params, Result};

use crate::catalog::{Multiplicity, PaneKind, PaneLifecycle, PaneRegistry, PaneType};
use crate::panehost::core::core_type::CoreType;

pub const PLACEMENT: &str = "placement";
pub const PICTURE_IN_PICTURE: &str = "pip";

pub fn chat_type() -> Result<PaneTypeId> {
    PaneTypeId::new(PaneTypeId::CHAT)
}

pub fn folder_type() -> Result<PaneTypeId> {
    PaneTypeId::new(PaneTypeId::FOLDER)
}

pub fn chat_params(thread: &str) -> Result<Params> {
    Params::default().with(THREAD_ID, thread)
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
        id: BROWSER_PANE_TYPE,
        title: "Browser",
        entry: "",
        kind: PaneKind::Web,
        lifecycle: PaneLifecycle::KeepAlive,
        multiplicity: Multiplicity::Many,
    },
    CoreType {
        id: PaneTypeId::SETTINGS,
        title: "Settings",
        entry: "",
        kind: PaneKind::Native,
        lifecycle: PaneLifecycle::Parkable,
        multiplicity: Multiplicity::PerParams,
    },
];

pub fn register_core_panes(
    registry: &mut PaneRegistry,
    chat_entry: &str,
) -> crate::Result<()> {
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

    fn registered() -> PaneRegistry {
        let mut registry = PaneRegistry::default();
        register_core_panes(&mut registry, "chat/index.html").unwrap();
        registry
    }

    const CASES: [(&str, bool); 6] = [
        (PaneTypeId::CHAT, true),
        (EDITOR, true),
        (CONSOLE, true),
        (TERMINAL, false),
        (BROWSER_PANE_TYPE, false),
        (PaneTypeId::SETTINGS, false),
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
