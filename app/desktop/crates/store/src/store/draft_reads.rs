use sidebar::ProjectId;

use crate::Store;
use crate::live::DraftThread;
use crate::plan::create::{draft, landing};

impl Store {
    #[must_use]
    pub fn home_draft(
        &self,
        project: &ProjectId,
    ) -> Option<DraftThread> {
        let id = daemonapi::Uuid::random().to_string();
        self.hub.read(|state| {
            let drafted = draft::home_draft(state, project, &id);
            drafted.ok().map(|(_, thread)| thread)
        })
    }

    #[must_use]
    pub fn settled_draft(
        &self,
        draft: DraftThread,
    ) -> DraftThread {
        self.hub
            .read(|state| crate::reads::owner_of::settled(state, draft))
    }

    #[must_use]
    pub fn drafts_new_threads(&self) -> bool {
        landing::chat_first(self.settings.get(landing::CHAT_BY_DEFAULT))
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use settings::Value;
    use sidebar::ProjectId;

    use crate::Store;
    use crate::test_support::local_store;

    const PROJECT: &str = r#"{"t":"entity","scope":"spaces","kind":"project","id":"p","v":1,"data":{"id":"p","name":"P"}}"#;

    fn hear(
        data: &Store,
        text: &str,
    ) {
        let frame = Frame::decode(text).unwrap();
        data.hub.edit(|state| state.apply("local", frame));
    }

    fn prefers(stored: Option<Value>) -> Store {
        let data = local_store(1);
        let hub = std::sync::Arc::clone(&data.hub);
        let reader = move |_: &settings::Key| hub.read(|_| stored.clone());
        data.settings.install(reader);
        data
    }

    #[tokio::test]
    async fn a_space_s_home_draft_exists_once_the_space_is_loaded() {
        let data = local_store(1);
        let project = ProjectId::from("p");
        assert_eq!(data.home_draft(&project), None, "not loaded");
        hear(&data, PROJECT);
        let draft = data.home_draft(&project).unwrap();
        assert!(crate::DraftThread::is_draft(&draft.id), "{}", draft.id);
        assert_eq!(
            (draft.space, draft.folder, draft.parent),
            ("p".into(), String::new(), String::new())
        );
    }

    const CASES: &[(Option<Value>, bool)] = &[
        (None, true),
        (Some(Value::Bool(true)), true),
        (Some(Value::Bool(false)), false),
    ];

    #[tokio::test]
    async fn new_threads_are_drafted_unless_the_terminal_is_the_default() {
        let wrong: Vec<_> = CASES
            .iter()
            .filter(|(stored, drafts)| prefers(stored.clone()).drafts_new_threads() != *drafts)
            .collect();
        assert!(wrong.is_empty(), "failed cases: {wrong:?}");
    }
}
