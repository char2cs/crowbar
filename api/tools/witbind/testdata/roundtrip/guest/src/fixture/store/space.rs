use crate::crowbar::extension::types::SpaceInfo;

pub fn first() -> SpaceInfo {
    SpaceInfo {
        id: "space-1".into(),
        name: "Space".into(),
        root: "/root".into(),
    }
}

pub fn list() -> Vec<SpaceInfo> {
    vec![
        first(),
        SpaceInfo {
            id: "space-2".into(),
            name: String::new(),
            root: "/".into(),
        },
    ]
}
