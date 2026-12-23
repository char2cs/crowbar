use crate::Store;
use crate::model::sidebar::reads::owner_of::OwnerOf;
use crate::model::sidebar::rows::emission::chat_member;

impl Store {
    pub fn chat_glyph(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.hub
            .read(|state| crate::model::sidebar::reads::chat::chat_glyph::of(state, chat))
    }

    pub fn chat_read_only(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.hub
            .read(|state| crate::model::sidebar::reads::chat::read_only::of(state, chat))
    }

    pub fn chat_owned_folder(
        &self,
        chat: &str,
    ) -> Option<OwnerOf> {
        self.hub
            .read(|state| crate::model::sidebar::reads::owner_of::of_thread(state, chat))
    }

    pub fn chat_project(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.hub
            .read(|state| crate::model::live::chat_project::of(state, chat))
    }

    pub fn chat_workspace(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.hub.read(|state| {
            state
                .hosts
                .iter()
                .find_map(|slot| slot.store.threads.get(chat))
                .map(|thread| thread.thread.clone())
        })
    }

    #[must_use]
    pub fn chat_started(
        &self,
        chat: &str,
    ) -> bool {
        self.hub.read(|state| {
            let mut hosts = state.hosts.iter();
            let record = hosts.find_map(|slot| slot.store.threads.get(chat));
            record.is_some_and(|record| record.is_running() || !record.title.is_empty())
        })
    }

    pub fn chat_root(
        &self,
        chat: &str,
    ) -> Option<std::path::PathBuf> {
        self.hub
            .read(|state| crate::model::live::workspace_root::of_chat(state, chat))
    }

    pub fn chat_remote_host(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.hub
            .read(|state| crate::model::live::workspace_root::remote_host_of(state, chat))
    }

    pub fn chat_host(
        &self,
        chat: &str,
    ) -> Option<String> {
        self.hub
            .read(|state| crate::model::live::workspace_root::host_id_of(state, chat))
    }

    #[must_use]
    pub fn revision(&self) -> u64 {
        self.hub.revision()
    }

    pub fn chat_row(
        &self,
        chat: &str,
    ) -> Option<sidebar::Row> {
        self.hub.read(|state| {
            state
                .hosts
                .iter()
                .find_map(|slot| chat_member::of(&state.intents.view(slot), chat))
        })
    }

    pub fn folder_tab_row(
        &self,
        folder: &str,
    ) -> Option<sidebar::Row> {
        self.hub.read(|state| {
            let held = state
                .hosts
                .iter()
                .find_map(|slot| slot.store.folders.get(folder))?;
            let label = held.style.label.clone();
            Some(sidebar::Row::new(
                folder,
                sidebar::RowKind::Folder,
                0,
                label,
            ))
        })
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use crate::test_support::local_store;

    #[tokio::test]
    async fn a_loaded_thread_reads_its_project_and_its_tab_row() {
        let data = local_store(1);
        let frame = Frame::decode(
            r#"{"t":"entity","scope":"space:p","kind":"thread","id":"c","v":1,"data":{"thread":"c","spaceId":"p","state":"running"}}"#,
        )
        .unwrap();
        data.hub.edit(|state| state.apply("local", frame));
        assert_eq!(data.chat_project("c").as_deref(), Some("p"));
        assert_eq!(data.chat_workspace("c").as_deref(), Some("c"));
        assert_eq!(data.chat_workspace("gone"), None);
        let row = data.chat_row("c").unwrap();
        assert_eq!(row.activity, sidebar::Activity::Working, "its turn runs");
        assert_eq!(data.revision(), 1, "the frame is the first edit");
        assert!(
            data.chat_row("gone").is_none(),
            "an unknown chat has no row"
        );
    }

    #[tokio::test]
    async fn a_folder_s_tab_is_named_by_the_folder_s_label() {
        let data = local_store(1);
        let frame = Frame::decode(
            r#"{"t":"entity","scope":"spaces","kind":"folder","id":"b","v":1,"data":{"id":"b","style":{"label":"Board"}}}"#,
        )
        .unwrap();
        data.hub.edit(|state| state.apply("local", frame));
        let labels = ["b", "gone"].map(|id| data.folder_tab_row(id).map(|row| row.label));
        assert_eq!(
            labels.map(|label| label.map(String::from)),
            [Some("Board".to_owned()), None]
        );
    }

    fn heard(
        data: &crate::Store,
        (version, fields): (u64, &str),
    ) {
        let frame = format!(
            r#"{{"t":"entity","scope":"space:p","kind":"thread","id":"c","v":{version},"data":{{"thread":"c","spaceId":"p",{fields}}}}}"#
        );
        let frame = Frame::decode(&frame).unwrap();
        data.hub.edit(|state| state.apply("local", frame));
    }

    type Started = (&'static str, (u64, &'static str), bool);

    const CASES: [Started; 4] = [
        ("listed, nothing sent", (1, r#""title":"""#), false),
        ("its first turn runs", (2, r#""state":"running""#), true),
        ("that turn left no title", (3, r#""state":"ready""#), false),
        ("titled", (4, r#""title":"Fix the build""#), true),
    ];

    fn started_after(
        data: &crate::Store,
        frame: (u64, &str),
    ) -> bool {
        heard(data, frame);
        data.chat_started("c")
    }

    #[tokio::test]
    async fn a_chat_has_started_once_a_turn_runs_or_it_has_a_title() {
        let data = local_store(1);
        assert!(!data.chat_started("c"), "unknown");
        let seen = CASES.map(|(name, frame, _)| (name, started_after(&data, frame)));
        assert_eq!(seen, CASES.map(|(name, _, started)| (name, started)));
    }
}
