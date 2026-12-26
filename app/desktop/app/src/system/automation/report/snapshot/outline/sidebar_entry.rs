use serde::Serialize;
use sidebar::Visibility;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
pub(crate) struct SidebarEntry {
    visible: bool,
}

impl SidebarEntry {
    pub(crate) fn of(visibility: Visibility) -> Self {
        Self {
            visible: visibility == Visibility::Open,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_sidebar_is_visible_only_while_open() {
        let cases = [(Visibility::Open, true), (Visibility::Closed, false)];
        for (visibility, visible) in cases {
            let json = serde_json::to_string(&SidebarEntry::of(visibility)).unwrap();
            assert_eq!(
                json,
                format!(r#"{{"visible":{visible}}}"#),
                "{visibility:?}"
            );
        }
    }
}
