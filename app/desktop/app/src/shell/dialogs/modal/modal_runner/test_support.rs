use store::extensions::{ModalDecl, ModalOpening};

pub(crate) fn opening(
    on_close: Option<&str>,
    when: Option<&str>,
) -> ModalOpening {
    ModalOpening {
        host_id: "local".into(),
        host: None,
        extension: "git".into(),
        extension_name: "Git".into(),
        action: "git.discard".into(),
        modal: decl(),
        on_close: on_close.map(str::to_owned),
        when: when.map(str::to_owned),
        params: vec![("folder".into(), "f".into())],
        space: Some("p1".into()),
        holds: true,
    }
}

fn decl() -> ModalDecl {
    ModalDecl {
        id: "discard".into(),
        title: "Discard".into(),
        entry: "ui/discard.html".into(),
        size: "small".into(),
        params: vec!["folder".into()],
    }
}
