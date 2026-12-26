use crate::crowbar::extension::types::{Folder, FolderSpec, FolderState, Font, Style, TitleFrom};

const REVISION: u64 = 1 << 40;

pub fn spec() -> FolderSpec {
    FolderSpec {
        space_id: "space-1".into(),
        key: "fk".into(),
        parent: Some("pk".into()),
        path: Some("/p".into()),
        style: Style {
            icon: "git".into(),
            font: Font::Mono,
            label: "Git".into(),
            subtext: Some("sub".into()),
            title_from: TitleFrom::Label,
            view: Some("view".into()),
        },
        state: FolderState::Busy("working".into()),
        for_thread: Some("th".into()),
    }
}

fn plain(font: Font, state: FolderState) -> FolderSpec {
    FolderSpec {
        space_id: "space-1".into(),
        key: "fk2".into(),
        parent: None,
        path: None,
        style: Style {
            icon: String::new(),
            font,
            label: "Plain".into(),
            subtext: None,
            title_from: TitleFrom::Thread,
            view: None,
        },
        state,
        for_thread: None,
    }
}

pub fn busy() -> Folder {
    Folder {
        spec: spec(),
        id: "id-1".into(),
        rev: REVISION,
        detached: true,
    }
}

pub fn list() -> Vec<Folder> {
    vec![
        busy(),
        Folder {
            spec: plain(Font::Heading, FolderState::Ready),
            id: "id-2".into(),
            rev: 0,
            detached: false,
        },
        Folder {
            spec: plain(Font::Text, FolderState::Failed("broken".into())),
            id: "id-3".into(),
            rev: 1,
            detached: false,
        },
    ]
}
