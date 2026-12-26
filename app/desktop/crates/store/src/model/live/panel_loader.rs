mod asked;
mod document_body;
pub(crate) mod file_target;
pub(crate) mod followed_ask;
mod reload_target;

pub(crate) use document_body::DocumentBody;
pub(crate) use file_target::FileTarget;
pub(crate) use reload_target::{ReloadTarget, load_all};

use crate::model::live::ChatPanel;
use crate::model::live::held::FileEntry;
use crate::model::live::state::{Hub, State};
use crate::model::live::{Outcome, OutcomeSink};

const ROOT_QUERY: &str = ".";
const FORBIDDEN: u16 = 403;
const LOAD_FOLDER: &str = "Load the folder";

pub(crate) fn tree_path(
    chat: &str,
    directory: &str,
) -> daemonapi::Route {
    let dir = Some(directory)
        .filter(|name| !name.is_empty())
        .unwrap_or(ROOT_QUERY);
    daemonapi::Route::file_tree(chat, dir)
}

async fn list_into(
    hub: &Hub,
    client: &daemonapi::Client,
    (chat, directory): (&str, &str),
) -> daemonapi::Result<()> {
    list_one(hub, client, (chat, directory)).await?;
    for below in hub.read(|state| shut_below(state, (chat, directory))) {
        relist(hub, client, (chat, &below)).await;
    }
    Ok(())
}

fn shut_below(
    state: &State,
    (chat, directory): (&str, &str),
) -> Vec<String> {
    let inside = |path: &&String| {
        let rest = path.strip_prefix(directory);
        rest.is_some_and(|rest| directory.is_empty() || rest.starts_with('/'))
    };
    let shut = state.panels.chat(chat).into_iter();
    shut.flat_map(|panel| panel.shut.iter().filter(inside))
        .cloned()
        .collect()
}

async fn relist(
    hub: &Hub,
    client: &daemonapi::Client,
    (chat, directory): (&str, &str),
) {
    if let Err(error) = list_one(hub, client, (chat, directory)).await {
        fail_listing(hub, (chat, directory), &error);
    }
}

async fn list_one(
    hub: &Hub,
    client: &daemonapi::Client,
    (chat, directory): (&str, &str),
) -> daemonapi::Result<()> {
    let entries = client
        .read::<Vec<FileEntry>>(tree_path(chat, directory))
        .await?;
    edit_chat(hub, chat, |panel| panel.list(directory, entries));
    Ok(())
}

pub(crate) async fn load_directory(
    hub: &Hub,
    client: &daemonapi::Client,
    (chat, directory): (&str, &str),
) {
    let listed = list_into(hub, client, (chat, directory)).await;
    if let Err(error) = listed {
        tracing::warn!(chat, directory, %error, "a directory could not be listed");
        fail_listing(hub, (chat, directory), &error);
    }
}

fn fail_listing(
    hub: &Hub,
    (chat, directory): (&str, &str),
    error: &daemonapi::Error,
) {
    if !directory.is_empty() {
        return fail_below(hub, (chat, directory), error);
    }
    if barred(error) {
        return edit_chat(hub, chat, ChatPanel::fail_root);
    }
    edit_chat(hub, chat, ChatPanel::fail_if_empty);
}

fn fail_below(
    hub: &Hub,
    (chat, directory): (&str, &str),
    error: &daemonapi::Error,
) {
    if barred(error) {
        edit_chat(hub, chat, |panel| panel.fail_folder(directory));
    }
}

fn barred(error: &daemonapi::Error) -> bool {
    matches!(
        error,
        daemonapi::Error::Refused {
            status: FORBIDDEN,
            ..
        }
    )
}

pub(crate) async fn load_reported(
    hub: &Hub,
    (client, outcome): (&daemonapi::Client, &OutcomeSink),
    at: (&str, &str),
) {
    let (chat, directory) = at;
    let Err(error) = list_into(hub, client, at).await else {
        return;
    };
    tracing::warn!(chat, directory, %error, "a directory could not be listed");
    if directory.is_empty() {
        return edit_chat(hub, chat, ChatPanel::fail_root);
    }
    fail_below(hub, at, &error);
    outcome(Outcome::Refused {
        title: LOAD_FOLDER.to_owned(),
        reason: error.to_string(),
    });
}

fn edit_chat(
    hub: &Hub,
    chat: &str,
    edit: impl FnOnce(&mut ChatPanel),
) {
    hub.edit_view(|state| state.panels.chat_mut(chat).map(edit));
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use super::*;
    use crate::model::live::Follower;
    use crate::test_support::{FakeDaemon, main_panel, state};

    fn rig() -> (Arc<Hub>, daemonapi::Client, Arc<FakeDaemon>) {
        let (mut state, daemon) = state();
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let client = state.hosts[0].client.clone();
        (Hub::new(state, Arc::new(|| {})), client, daemon)
    }

    const TREE: &str = r#"[{"name":"a.txt","path":"a.txt","type":"file"}]"#;

    #[tokio::test]
    async fn the_listing_fills_from_the_daemon_and_ignores_other_chats_and_refusals() {
        let (hub, client, daemon) = rig();
        hub.edit_view(|state| state.panels.follow(Follower::MAIN, Some("bo".into())));
        load_directory(&hub, &client, ("bo", "")).await;
        assert!(
            hub.read(|state| main_panel(state).listings.is_empty()),
            "a refused read changes nothing"
        );
        daemon.ok("GET", "/v1/threads/bo/files/tree?path=.", TREE);
        load_directory(&hub, &client, ("other", "")).await;
        load_directory(&hub, &client, ("bo", "")).await;
        assert_eq!(hub.read(|state| main_panel(state).listings.len()), 1);
    }

    #[tokio::test]
    async fn an_empty_root_that_cannot_be_listed_again_reads_as_unreadable() {
        let (hub, client, daemon) = rig();
        hub.edit_view(|state| state.panels.follow(Follower::MAIN, Some("bo".into())));
        daemon.ok("GET", "/v1/threads/bo/files/tree?path=.", "[]");
        load_directory(&hub, &client, ("bo", "")).await;
        let unreadable = || hub.read(|state| main_panel(state).root_unreadable());
        assert!(!unreadable());
        daemon.answer(("GET", "/v1/threads/bo/files/tree?path=."), 500, INJECTED);
        load_directory(&hub, &client, ("bo", "")).await;
        assert!(unreadable());
    }

    const ROOT_ROUTE: &str = "/v1/threads/bo/files/tree?path=.";

    async fn unreadable_after(
        (hub, client, daemon): (&Hub, &daemonapi::Client, &FakeDaemon),
        status: u16,
    ) -> bool {
        daemon.answer(("GET", ROOT_ROUTE), status, INJECTED);
        load_directory(hub, client, ("bo", "")).await;
        hub.read(|state| main_panel(state).root_unreadable())
    }

    #[tokio::test]
    async fn a_listed_root_that_may_no_longer_be_read_says_so_and_a_passing_fault_keeps_it() {
        let (hub, client, daemon) = rig();
        hub.edit_view(|state| state.panels.follow(Follower::MAIN, Some("bo".into())));
        daemon.ok("GET", ROOT_ROUTE, TREE);
        load_directory(&hub, &client, ("bo", "")).await;
        let rig = (hub.as_ref(), &client, daemon.as_ref());
        assert!(!unreadable_after(rig, 500).await, "a passing fault");
        assert!(unreadable_after(rig, 403).await, "no permission");
    }

    #[tokio::test]
    async fn a_folder_below_the_root_that_may_no_longer_be_read_is_marked_so() {
        const ROUTE: &str = "/v1/threads/bo/files/tree?path=src";
        let (hub, client, daemon) = rig();
        hub.edit_view(|state| state.panels.follow(Follower::MAIN, Some("bo".into())));
        daemon.ok("GET", ROUTE, TREE);
        load_directory(&hub, &client, ("bo", "src")).await;
        daemon.answer(("GET", ROUTE), 403, INJECTED);
        load_directory(&hub, &client, ("bo", "src")).await;
        let shut = || hub.read(|state| main_panel(state).shut.contains("src"));
        assert!(shut());
        daemon.ok("GET", ROUTE, TREE);
        load_directory(&hub, &client, ("bo", "src")).await;
        assert!(!shut(), "listed again");
    }

    const SRC: &str = "/v1/threads/bo/files/tree?path=src";
    const DEEP: &str = "/v1/threads/bo/files/tree?path=src/a";

    #[tokio::test]
    async fn a_folder_first_opened_while_it_may_not_be_read_is_marked_so() {
        let (hub, client, daemon) = rig();
        hub.edit_view(|state| state.panels.follow(Follower::MAIN, Some("bo".into())));
        daemon.answer(("GET", SRC), 403, INJECTED);
        let (sink, _heard) = heard();
        load_reported(&hub, (&client, &sink), ("bo", "src")).await;
        assert!(hub.read(|state| main_panel(state).shut.contains("src")));
    }

    #[tokio::test]
    async fn a_folder_read_again_lists_the_marked_folders_inside_it_again() {
        let (hub, client, daemon) = rig();
        hub.edit_view(|state| state.panels.follow(Follower::MAIN, Some("bo".into())));
        daemon.answer(("GET", DEEP), 403, INJECTED);
        load_directory(&hub, &client, ("bo", "src/a")).await;
        daemon.ok("GET", SRC, "[]");
        daemon.ok("GET", DEEP, TREE);
        load_directory(&hub, &client, ("bo", "src")).await;
        assert!(!hub.read(|state| main_panel(state).shut.contains("src/a")));
    }

    type Heard = Arc<std::sync::Mutex<Vec<Outcome>>>;

    fn heard() -> (OutcomeSink, Heard) {
        let heard = Heard::default();
        let keep = Arc::clone(&heard);
        let sink: OutcomeSink = Arc::new(move |outcome| keep.lock().unwrap().push(outcome));
        (sink, heard)
    }

    fn titles(heard: &Heard) -> Vec<(String, String)> {
        let heard = heard.lock().unwrap();
        let refused = heard.iter().filter_map(|outcome| match outcome {
            Outcome::Refused { title, reason } => Some((title.clone(), reason.clone())),
            _ => None,
        });
        refused.collect()
    }

    async fn failed(
        hub: &Hub,
        client: &daemonapi::Client,
        directory: &str,
    ) -> Vec<(String, String)> {
        let (sink, heard) = heard();
        load_reported(hub, (client, &sink), ("hc", directory)).await;
        titles(&heard)
    }

    const INJECTED: &str = r#"{"success":false,"error":"rig fault: injected 500"}"#;

    type ListingCase = (&'static str, &'static str, Option<&'static str>);

    const FAILED_LISTING_CASES: [ListingCase; 2] = [
        ("", "/v1/threads/hc/files/tree?path=.", None),
        (
            "src",
            "/v1/threads/hc/files/tree?path=src",
            Some("Load the folder"),
        ),
    ];

    #[test]
    fn only_a_folder_below_the_root_is_toasted_as_the_panel_says_the_root_is_unreadable() {
        let runtime = tokio::runtime::Builder::new_current_thread()
            .enable_all()
            .build()
            .unwrap();
        let (hub, client, daemon) = rig();
        hub.edit(|state| crate::test_support::ask(state, "hc"));
        for (directory, route, title) in FAILED_LISTING_CASES {
            daemon.answer(("GET", route), 500, INJECTED);
            let heard = runtime.block_on(failed(&hub, &client, directory));
            let said = title
                .into_iter()
                .map(|title| (title.to_owned(), "rig fault: injected 500".to_owned()))
                .collect::<Vec<_>>();
            assert_eq!(heard, said, "{directory:?}");
        }
        let phase = hub
            .read(|state| crate::model::sidebar::reads::file::files::phase(state, Follower::MAIN));
        assert_eq!(phase, sidebar::FolderPhase::Unreadable);
    }

    #[tokio::test]
    async fn a_folder_whose_name_needs_escaping_is_listed() {
        let (hub, client, daemon) = rig();
        let route = "/v1/threads/hc/files/tree?path=002%20-%20Daily/%26%23%C3%A9";
        daemon.ok("GET", route, "[]");
        let heard = failed(&hub, &client, "002 - Daily/&#é").await;
        assert_eq!(heard, []);
    }
}
