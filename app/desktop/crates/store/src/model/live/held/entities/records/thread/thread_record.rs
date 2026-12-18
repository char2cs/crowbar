use daemonapi::Switch;
use serde::Deserialize;

use crate::model::live::held::entities::ChatRecord;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(rename_all = "camelCase", default)]
pub(crate) struct ThreadRecord {
    pub(crate) thread: String,
    pub(crate) space_id: String,
    pub(crate) folder_id: String,
    pub(crate) parent_thread_id: String,
    pub(crate) order: i64,
    pub(crate) title: String,
    pub(crate) state: String,
}

impl ThreadRecord {
    pub(crate) fn chat(&self) -> ChatRecord {
        ChatRecord {
            id: self.thread.clone(),
            project_id: self.space_id.clone(),
            title: self.title.clone(),
            working: Switch::from(Some(self.state == "running")),
            parent_id: self.parent_thread_id.clone(),
            order: self.order,
            ..ChatRecord::default()
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_running_thread_draws_as_a_working_chat_with_its_title() {
        let thread = ThreadRecord {
            thread: "t".into(),
            space_id: "s".into(),
            title: "Fix it".into(),
            state: "running".into(),
            ..ThreadRecord::default()
        };
        let chat = thread.chat();
        assert_eq!(
            (
                chat.id.as_str(),
                chat.project_id.as_str(),
                chat.title.as_str()
            ),
            ("t", "s", "Fix it")
        );
        assert!(chat.working.is_on());
        let ready = ThreadRecord {
            state: "ready".into(),
            ..thread
        };
        assert!(!ready.chat().working.is_on());
    }
}
