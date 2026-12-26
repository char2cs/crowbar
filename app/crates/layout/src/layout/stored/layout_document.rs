use std::borrow::Cow;
use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};
use serde_json::Value;

use crate::identity::space_id::SpaceId;
use crate::identity::tab_id::TabId;
use crate::layout::Layout;
use crate::layout::stored::schema::SCHEMA_VERSION;
use crate::layout::tab::Tab;

#[derive(Debug, Serialize, Deserialize)]
#[serde(rename_all = "camelCase", deny_unknown_fields)]
pub(crate) struct LayoutDocument<'a> {
    pub(crate) version: u32,
    pub(crate) tabs: Cow<'a, [Tab]>,
    pub(crate) shown: Cow<'a, BTreeMap<SpaceId, TabId>>,
    #[serde(default, skip_serializing_if = "<[Value]>::is_empty")]
    pub(crate) closed: Cow<'a, [Value]>,
}

impl<'a> LayoutDocument<'a> {
    pub(crate) fn of(
        layout: &'a Layout,
        closed: &'a [Value],
    ) -> Self {
        Self {
            version: SCHEMA_VERSION,
            tabs: Cow::Borrowed(&layout.tabs),
            shown: Cow::Borrowed(&layout.shown),
            closed: Cow::Borrowed(closed),
        }
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use crate::layout::stored::model::{load, store};
    use crate::test_support::layout_fixtures::sample as layout;

    #[test]
    fn what_was_closed_is_stored_beside_the_layout_and_may_be_absent() {
        let closed = [json!({"tab": 2}), json!("anything the shell keeps")];
        let bytes = store(&layout(), &closed).unwrap();
        let mut loaded = load(&bytes).unwrap();
        assert_eq!(loaded.layout(), &layout(), "the layout beside it");
        assert_eq!(loaded.take_closed(), closed, "in the order given");
        let without = store(&layout(), &[]).unwrap();
        assert_eq!(without, serde_json::to_vec(&layout()).unwrap(), "left out");
        let mut older = load(&without).unwrap();
        assert_eq!(older.layout(), &layout(), "an older document loads");
        assert!(older.take_closed().is_empty(), "with nothing closed");
    }
}
