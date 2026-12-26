use crate::Store;
use crate::extensions::runtime::host::host_extensions::HostExtensions;
use crate::extensions::runtime::lifecycle::state::standing::Standing;
use crate::model::live::thread_folder::owned_folder;
use crate::model::live::{FolderRecord, State};
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::reads::owner_of::is_owned;

const THREAD_VIEW: &str = "thread";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ViewTarget {
    pub extension: String,
    pub name: String,
    pub view: String,
    pub on: bool,
}

impl HostExtensions {
    pub(crate) fn standing_of(
        &self,
        extension: &str,
    ) -> Option<Standing> {
        let rows = self.rows();
        let row = rows.iter().find(|row| row.id == extension)?;
        Some(Standing {
            name: row.name.clone(),
            on: row.enabled(),
        })
    }

    pub(crate) fn folder_view(
        &self,
        folder: &FolderRecord,
    ) -> Option<ViewTarget> {
        if !is_owned(folder) || folder.style.view.is_empty() {
            return None;
        }
        let standing = self.standing_of(&folder.owner)?;
        Some(ViewTarget {
            extension: folder.owner.clone(),
            name: standing.name,
            view: folder.style.view.clone(),
            on: standing.on,
        })
    }

    pub(crate) fn thread_view(
        &self,
        owned: &FolderRecord,
    ) -> Option<ViewTarget> {
        let standing = self.standing_of(&owned.owner)?;
        if !standing.on {
            return self.folder_view(owned);
        }
        let entries = self.entries();
        let entry = entries.iter().find(|entry| entry.id == owned.owner)?;
        let view = entry
            .views
            .iter()
            .find(|view| view.applies_to == THREAD_VIEW)?;
        Some(ViewTarget {
            extension: owned.owner.clone(),
            name: standing.name,
            view: view.id.clone(),
            on: true,
        })
    }
}

fn of_folder(
    state: &State,
    folder: &str,
) -> Option<ViewTarget> {
    state.hosts.iter().find_map(|slot| {
        let record = slot.store.folders.get(folder)?;
        slot.extensions.folder_view(record)
    })
}

fn of_thread(
    state: &State,
    chat: &str,
) -> Option<ViewTarget> {
    state.hosts.iter().find_map(|slot| {
        let owned = owned_folder(&slot.store, chat)?;
        slot.extensions.thread_view(owned)
    })
}

fn standing_in(
    state: &State,
    (space, extension): (&str, &str),
) -> Option<Standing> {
    host_of(state, space)?.extensions.standing_of(extension)
}

impl Store {
    pub fn folder_view(
        &self,
        folder: &str,
    ) -> Option<ViewTarget> {
        self.hub.read(|state| of_folder(state, folder))
    }

    pub fn thread_view(
        &self,
        chat: &str,
    ) -> Option<ViewTarget> {
        self.hub.read(|state| of_thread(state, chat))
    }

    pub fn extension_standing(
        &self,
        space: &str,
        extension: &str,
    ) -> Option<Standing> {
        self.hub
            .read(|state| standing_in(state, (space, extension)))
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use serde_json::json;

    use super::*;
    use crate::test_support::connected;

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"dw","name":"Deterministic Workflows","#,
        r#""views":[{"id":"board","entry":"ui/board.html","for":"folder"},"#,
        r#"{"id":"run","entry":"ui/run.html","for":"thread"}]},"#,
        r#"{"id":"git","name":"Git"}]}"#,
    );
    const RECORDS: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"dw","desired":"enabled","state":"running"},"#,
        r#"{"id":"git","desired":"enabled","state":"running"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );
    const RECORDS_DW_OFF: &str = concat!(
        r#"{"extensions":["#,
        r#"{"id":"dw","desired":"disabled","state":"off"},"#,
        r#"{"id":"git","desired":"enabled","state":"running"}"#,
        r#"],"safeMode":{"active":false,"blamed":[]}}"#,
    );

    fn folder(
        owner: &str,
        view: &str,
    ) -> FolderRecord {
        serde_json::from_value(json!({
            "id": "f", "owner": owner, "style": {"view": view},
        }))
        .unwrap()
    }

    type Case<'a> = (
        &'a str,
        &'a HostExtensions,
        FolderRecord,
        Option<ViewTarget>,
    );

    fn check_folder_view((name, extensions, record, expected): Case<'_>) {
        assert_eq!(extensions.folder_view(&record), expected, "{name}");
    }

    fn check_thread_view((name, extensions, record, expected): Case<'_>) {
        assert_eq!(extensions.thread_view(&record), expected, "{name}");
    }

    #[tokio::test]
    async fn an_enterable_folder_names_its_view_and_whether_its_owner_is_on() {
        let on = connected(CONTRIBUTIONS, RECORDS).await;
        let off = connected(CONTRIBUTIONS, RECORDS_DW_OFF).await;
        let target = |on| ViewTarget {
            extension: "dw".into(),
            name: "Deterministic Workflows".into(),
            view: "board".into(),
            on,
        };
        let cases = [
            ("owner on", &on, folder("dw", "board"), Some(target(true))),
            (
                "owner off",
                &off,
                folder("dw", "board"),
                Some(target(false)),
            ),
            ("no view", &on, folder("dw", ""), None),
            ("a user folder", &on, folder("user", "board"), None),
            ("an unowned folder", &on, folder("", "board"), None),
            ("an unknown owner", &on, folder("gone", "board"), None),
        ];
        cases.into_iter().for_each(check_folder_view);
    }

    #[tokio::test]
    async fn a_thread_view_applies_only_where_its_owner_declares_one() {
        let on = connected(CONTRIBUTIONS, RECORDS).await;
        let off = connected(CONTRIBUTIONS, RECORDS_DW_OFF).await;
        let run = Some(ViewTarget {
            extension: "dw".into(),
            name: "Deterministic Workflows".into(),
            view: "run".into(),
            on: true,
        });
        let held = Some(ViewTarget {
            view: "board".into(),
            on: false,
            ..run.clone().unwrap()
        });
        let cases = [
            ("declared", &on, folder("dw", ""), run),
            (
                "owner off in an enterable folder",
                &off,
                folder("dw", "board"),
                held,
            ),
            ("owner off in a plain folder", &off, folder("dw", ""), None),
            ("an owner with no thread view", &on, folder("git", ""), None),
        ];
        cases.into_iter().for_each(check_thread_view);
    }

    #[tokio::test]
    async fn a_thread_view_is_its_keyed_folders_even_when_filed_elsewhere() {
        let (mut state, _) = crate::test_support::state();
        state.hosts[0].extensions = Arc::new(connected(CONTRIBUTIONS, RECORDS).await);
        let keyed = json!({"id": "k", "owner": "dw", "forThread": "hc"});
        state.hosts[0]
            .store
            .folders
            .put("k", 1, serde_json::from_value(keyed).unwrap());
        let view = of_thread(&state, "hc").map(|target| target.view);
        assert_eq!(view.as_deref(), Some("run"));
    }

    #[tokio::test]
    async fn an_extension_stands_on_or_off_under_its_name() {
        let off = connected(CONTRIBUTIONS, RECORDS_DW_OFF).await;
        let standing = off.standing_of("dw");
        let expected = Standing {
            name: "Deterministic Workflows".into(),
            on: false,
        };
        assert_eq!(standing, Some(expected));
        assert_eq!(off.standing_of("gone"), None);
    }
}
