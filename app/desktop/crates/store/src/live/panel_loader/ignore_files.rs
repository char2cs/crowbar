use crate::live::held::FileEntry;
use crate::live::panel_loader::document_body::DocumentBody;
use crate::live::panel_loader::file_target;
use crate::live::panel_loader::listed_directory::ListedDirectory;
use crate::live::state::Hub;

const IGNORE_FILE: &str = ".gitignore";

fn listed(entries: &[FileEntry]) -> Option<&FileEntry> {
    entries
        .iter()
        .find(|entry| entry.name == IGNORE_FILE && !entry.is_directory())
}

pub(crate) async fn learn(
    hub: &Hub,
    client: &daemonapi::Client,
    listing: &ListedDirectory<'_>,
) {
    let ListedDirectory {
        chat,
        directory,
        entries,
    } = *listing;
    let Some(file) = listed(entries) else {
        return;
    };
    let target = hub.read(|state| {
        let held = state.panels.chat(chat).is_some();
        file_target::of_chat(state, chat).ok().filter(|_| held)
    });
    let Some(workspace) = target else {
        return;
    };
    let route = daemonapi::Route::document_content(&workspace.workspace, &file.path);
    let Ok(body) = client
        .read::<DocumentBody>(route)
        .await
        .inspect_err(|error| tracing::warn!(chat, %error, "a .gitignore could not be read"))
    else {
        return;
    };
    super::edit_chat(hub, chat, |panel| {
        panel.learn_ignore(directory, &body.content);
    });
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use daemonapi::EntryKind;

    use crate::test_support::state;

    fn entry(
        name: &str,
        kind: &str,
    ) -> FileEntry {
        FileEntry {
            name: name.into(),
            path: format!("sub/{name}"),
            kind: kind.into(),
        }
    }

    fn quiet(state: crate::live::state::State) -> Arc<Hub> {
        Hub::new(state, Arc::new(|| {}))
    }

    fn hides_log(hub: &Hub) -> bool {
        hub.read(|state| {
            let panel = state.panels.chat("hc");
            panel.is_some_and(|panel| panel.ignores.ignores("sub/a.log", EntryKind::File))
        })
    }

    #[test]
    fn only_a_file_named_gitignore_is_read() {
        let cases = [
            (vec![entry(".gitignore", "file")], true),
            (vec![entry(".gitignore", "directory")], false),
            (vec![entry("a.txt", "file")], false),
            (Vec::new(), false),
        ];
        for (entries, found) in cases {
            assert_eq!(listed(&entries).is_some(), found, "{entries:?}");
        }
    }

    #[tokio::test]
    async fn the_rules_of_a_listed_file_apply_to_the_followed_workspace_only() {
        let (mut state, daemon) = state();
        state
            .panels
            .follow(crate::live::Follower::MAIN, Some("hc".into()));
        let client = state.hosts[0].client.clone();
        let hub = quiet(state);
        let route = "/v0/documents/content?workspace=hw&path=sub/.gitignore";
        daemon.ok("GET", route, r#"{"content":"*.log"}"#);
        let entries = [entry(".gitignore", "file")];
        let elsewhere = ListedDirectory {
            chat: "other",
            directory: "sub",
            entries: &entries,
        };
        learn(&hub, &client, &elsewhere).await;
        assert!(!hides_log(&hub));
        let followed = ListedDirectory {
            chat: "hc",
            ..elsewhere
        };
        learn(&hub, &client, &followed).await;
        assert!(hides_log(&hub));
    }
}
