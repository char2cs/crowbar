use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct MovingTo {
    pub(crate) folder_id: String,
    pub(crate) parent_thread_id: String,
    pub(crate) order: usize,
    pub(crate) following: Vec<String>,
}

impl MovingTo {
    pub(crate) fn parent(
        &self,
        has_thread: &dyn Fn(&str) -> bool,
    ) -> &str {
        if !has_thread(&self.parent_thread_id) {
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
        const CASES: [(&str, &str); 4] = [
            (r#"{"folderId":"f","parentThreadId":"t","order":2}"#, "t"),
            (r#"{"folderId":"f","parentThreadId":"gone","order":2}"#, "f"),
            (r#"{"folderId":"f","order":2}"#, "f"),
            (r#"{"order":2}"#, ""),
        ];
        for (json, parent) in CASES {
            let to = serde_json::from_str::<MovingTo>(json).unwrap();
            assert_eq!(
                (to.parent(&|id| id == "t"), to.order),
                (parent, 2),
                "{json}"
            );
        }
    }
}
