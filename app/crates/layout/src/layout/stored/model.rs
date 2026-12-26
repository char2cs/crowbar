use serde_json::Value;

use crate::error::{Error, Result};
use crate::layout::Layout;
use crate::layout::stored::layout_document::LayoutDocument;
use crate::layout::stored::restored::Restored;

pub fn load(stored: &[u8]) -> Result<Restored> {
    let value =
        serde_json::from_slice(stored).map_err(|source| Error::Unreadable(source.to_string()))?;
    Layout::from_stored(value)
}

pub fn store(
    layout: &Layout,
    closed: &[Value],
) -> Result<Vec<u8>> {
    serde_json::to_vec(&LayoutDocument::of(layout, closed))
        .map_err(|source| Error::Unreadable(source.to_string()))
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::identity::tab_id::TabId;
    use crate::layout::command::Command;
    use crate::layout::stored::schema::SCHEMA_VERSION;

    fn layout() -> Layout {
        let mut layout = Layout::default();
        layout
            .apply(Command::AddTab {
                id: TabId(1),
                title: "one".into(),
                space: crate::SpaceId::default(),
            })
            .unwrap();
        layout
    }

    #[test]
    fn a_stored_layout_loads_back_and_another_version_loads_as_the_default() {
        assert_eq!(
            load(&store(&layout(), &[]).unwrap()).unwrap().layout(),
            &layout(),
            "round trip"
        );
        let unversioned = json!({"tabs": [{"id": 1, "title": "one", "panes": {}, "tree": null, "focused": null}], "active": 1});
        let newer = json!({"version": SCHEMA_VERSION + 1, "tabs": 3});
        for other in [unversioned, newer] {
            let loaded = load(other.to_string().as_bytes()).unwrap();
            assert_eq!(loaded.layout(), &Layout::default(), "{other}");
            assert!(loaded.of_another_version(), "said so: {other}");
        }
    }

    #[test]
    fn unreadable_and_broken_data_are_distinct_errors() {
        let broken = json!({"version": SCHEMA_VERSION, "tabs": [], "shown": {"": 4}});
        let shape = json!({"version": SCHEMA_VERSION, "tabs": 3});
        let cases = [
            (
                "syntax",
                b"not json".to_vec(),
                Error::Unreadable(String::new()),
            ),
            (
                "shape",
                shape.to_string().into_bytes(),
                Error::Unreadable(String::new()),
            ),
            (
                "invariant",
                broken.to_string().into_bytes(),
                Error::Invalid(""),
            ),
        ];
        for (name, bytes, kind) in cases {
            let error = load(&bytes).unwrap_err();
            assert_eq!(
                std::mem::discriminant(&error),
                std::mem::discriminant(&kind),
                "{name}"
            );
        }
    }
}
