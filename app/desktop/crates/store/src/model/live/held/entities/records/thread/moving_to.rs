use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct MovingTo {
    pub(crate) folder_id: String,
    pub(crate) parent_thread_id: String,
    pub(crate) order: usize,
}

impl MovingTo {
    pub(crate) fn parent(&self) -> &str {
        if self.parent_thread_id.is_empty() {
            return &self.folder_id;
        }
        &self.parent_thread_id
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_move_goes_under_its_thread_or_into_its_folder_or_to_the_top() {
        const CASES: [(&str, &str); 3] = [
            (r#"{"folderId":"f","parentThreadId":"t","order":2}"#, "t"),
            (r#"{"folderId":"f","order":2}"#, "f"),
            (r#"{"order":2}"#, ""),
        ];
        for (json, parent) in CASES {
            let to = serde_json::from_str::<MovingTo>(json).unwrap();
            assert_eq!((to.parent(), to.order), (parent, 2), "{json}");
        }
    }
}
