use std::sync::Arc;

use daemonapi::Call;
use serde_json::json;
use sidebar::Error;

use crate::model::live::DocumentBody;
use crate::model::live::Hub;
use crate::model::live::PlanError;
use crate::model::live::ReloadTarget;
use crate::model::live::{FileTarget, panel_loader::file_target};
use crate::model::live::{Outcome, OutcomeSink};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::runner;
use crate::model::sidebar::sidebar_commands::SidebarCommands;
use crate::model::sidebar::sidebar_commands::creation::new_entry::NewEntry;
use crate::model::sidebar::sidebar_commands::file::file_session::{PATH_KEY, parent_of};

const MOVE_FAILED: &str = "Move Failed";

fn titled(title: &str) -> impl FnOnce(Plan) -> Plan + '_ {
    move |plan| plan.failing_as(Some(title.to_owned()))
}

fn patched<'a>(
    (path, new_path): (&'a str, &'a str)
) -> impl FnOnce(&FileTarget) -> (Call, Vec<String>, After) + 'a {
    move |target| {
        let body = json!({PATH_KEY: path, "newPath": new_path});
        let left_and_entered = vec![parent_of(path), parent_of(new_path)];
        (
            Call::patch(target.files_route()).json(body),
            left_and_entered,
            After::move_file(&target.chat, (path, new_path)),
        )
    }
}

async fn change_and_reload(
    hub: &Hub,
    plan: Plan,
    outcome: &OutcomeSink,
    reloads: Vec<ReloadTarget>,
) {
    runner::run(hub, plan, outcome).await;
    for reload in reloads {
        reload.load(hub).await;
    }
}

async fn say_content(
    client: &daemonapi::Client,
    route: daemonapi::Route,
    outcome: &OutcomeSink,
) {
    let said = match client.read::<DocumentBody>(route).await {
        Ok(body) => Outcome::CopyText(body.content),
        Err(error) => Outcome::Refused {
            title: "Copy the file content".to_owned(),
            reason: error.to_string(),
        },
    };
    outcome(said);
}

impl SidebarCommands {
    fn change_files(
        &self,
        failing: impl FnOnce(Plan) -> Plan,
        make: impl FnOnce(&FileTarget) -> (Call, Vec<String>, After),
    ) -> Result<(), Error> {
        let target = self
            .hub
            .read(|state| file_target::of(state, self.follower))
            .map_err(Error::from)?;
        let (call, mut directories, after) = make(&target);
        directories.dedup();
        let plan = failing(Plan::of(&target.host, vec![call]).then(after));
        let (hub, outcome) = (Arc::clone(&self.hub), Arc::clone(&self.outcome));
        let client = self.hub.read(|state| state.client_of_chat(&target.chat));
        let reload = |directory| ReloadTarget {
            client: client.clone(),
            chat: target.chat.clone(),
            directory,
        };
        let reloads = directories.into_iter().map(reload).collect();
        self.handle
            .spawn(async move { change_and_reload(&hub, plan, &outcome, reloads).await });
        Ok(())
    }

    pub(crate) fn create_entry(
        &self,
        path: &str,
        entry: NewEntry,
    ) -> Result<(), Error> {
        self.change_files(std::convert::identity, |target| {
            let body = json!({PATH_KEY: path, "type": entry.kind()});
            (
                Call::post(target.files_route()).json(body),
                vec![parent_of(path)],
                After::Nothing,
            )
        })
    }

    pub(crate) fn duplicate_file(
        &self,
        (source, destination): (&str, &str),
        failure: &str,
    ) -> Result<(), Error> {
        self.change_files(titled(failure), |target| {
            let body = json!({"sourcePath": source, "destPath": destination});
            let route = format!("{}/copy", target.files_route());
            let entered = vec![parent_of(destination)];
            (Call::post(route).json(body), entered, After::Nothing)
        })
    }

    pub(crate) fn rename_file(
        &self,
        path: &str,
        new_path: &str,
    ) -> Result<(), Error> {
        self.change_files(titled("Rename failed"), patched((path, new_path)))
    }

    pub(crate) fn move_file(
        &self,
        path: &str,
        new_path: &str,
    ) -> Result<(), Error> {
        let lead = format!("Failed to move {}", sidebar::PathText::new(path).base());
        let failing = |plan: Plan| titled(MOVE_FAILED)(plan).alerting(lead);
        self.change_files(failing, patched((path, new_path)))
    }

    pub(crate) fn delete_file(
        &self,
        path: &str,
    ) -> Result<(), Error> {
        self.change_files(std::convert::identity, |target| {
            let body = json!({PATH_KEY: path});
            (
                Call::delete(target.files_route()).json(body),
                vec![parent_of(path)],
                After::Nothing,
            )
        })
    }

    pub(crate) fn copy_file_content(
        &self,
        path: &str,
    ) -> Result<(), Error> {
        let target = self
            .hub
            .read(|state| file_target::of(state, self.follower))
            .map_err(Error::from)?;
        let client = self
            .hub
            .read(|state| state.client_of_chat(&target.chat))
            .ok_or(PlanError::WorkspaceNotLoaded)?;
        let route = daemonapi::Route::document_content(&target.chat, path);
        let outcome = Arc::clone(&self.outcome);
        self.handle
            .spawn(async move { say_content(&client, route, &outcome).await });
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Mutex;

    use super::*;
    use crate::model::live::{Follower, State};
    use crate::test_support::{FakeDaemon, followed_commands, seed_row};

    type Said = Arc<Mutex<Vec<Outcome>>>;

    fn commands() -> (SidebarCommands, Arc<FakeDaemon>, Said) {
        let said = Said::default();
        let sink = Arc::clone(&said);
        let outcome: OutcomeSink = Arc::new(move |outcome| sink.lock().unwrap().push(outcome));
        let (commands, daemon) = followed_commands(outcome, &Arc::default());
        (commands, daemon, said)
    }

    async fn until_seen(
        daemon: &FakeDaemon,
        method: &str,
        path: &str,
    ) -> Option<serde_json::Value> {
        let mut body = None;
        while body.is_none() {
            let call = daemon
                .seen()
                .into_iter()
                .find(|call| call.method == method && call.path == path);
            body = call.and_then(|call| call.body);
            tokio::task::yield_now().await;
        }
        body
    }

    async fn until_said(
        said: &Said,
        count: usize,
    ) -> Vec<Outcome> {
        while said.lock().unwrap().len() < count {
            tokio::task::yield_now().await;
        }
        said.lock().unwrap().clone()
    }

    #[tokio::test]
    async fn each_file_change_calls_its_route_with_workspace_relative_paths() {
        let (commands, daemon, _) = commands();
        let files = "/v1/threads/hc/files";
        daemon.ok("POST", files, "{}");
        daemon.ok("POST", &format!("{files}/copy"), "{}");
        daemon.ok("PATCH", files, "{}");
        daemon.ok("DELETE", files, "{}");
        daemon.ok("GET", &format!("{files}/tree?path=src"), "[]");
        commands
            .create_entry("src/new", NewEntry::Directory)
            .unwrap();
        commands
            .duplicate_file(("src/a", "src/b"), "Duplicate failed")
            .unwrap();
        commands.rename_file("src/b", "src/c").unwrap();
        commands.delete_file("src/c").unwrap();
        let made = until_seen(&daemon, "POST", files).await;
        let copied = until_seen(&daemon, "POST", &format!("{files}/copy")).await;
        let moved = until_seen(&daemon, "PATCH", files).await;
        let gone = until_seen(&daemon, "DELETE", files).await;
        assert_eq!(made, Some(json!({"path": "src/new", "type": "dir"})));
        assert_eq!(
            copied,
            Some(json!({"sourcePath": "src/a", "destPath": "src/b"}))
        );
        assert_eq!(moved, Some(json!({"path": "src/b", "newPath": "src/c"})));
        assert_eq!(gone, Some(json!({"path": "src/c"})));
    }

    fn follow_row(
        state: &mut State,
        follower: Follower,
    ) {
        seed_row(state, ("r", ""));
        state.panels.follow(follower, Some("row:p:r".into()));
    }

    #[tokio::test]
    async fn a_followed_row_s_files_are_listed_and_changed_under_the_row() {
        let (commands, daemon, _) = commands();
        commands
            .hub
            .edit(|state| follow_row(state, commands.follower));
        let files = "/v1/spaces/p/folders/r/files";
        daemon.ok("POST", files, "{}");
        daemon.ok("PATCH", files, "{}");
        daemon.ok("GET", &format!("{files}/tree?path=src"), "[]");
        commands
            .create_entry("src/new", NewEntry::Directory)
            .unwrap();
        commands.rename_file("src/b", "src/c").unwrap();
        let made = until_seen(&daemon, "POST", files).await;
        let moved = until_seen(&daemon, "PATCH", files).await;
        assert_eq!(made, Some(json!({"path": "src/new", "type": "dir"})));
        assert_eq!(moved, Some(json!({"path": "src/b", "newPath": "src/c"})));
    }

    async fn listed_after(
        daemon: &FakeDaemon,
        last: &str,
    ) -> Vec<String> {
        let tree = "/v1/threads/hc/files/tree?path=";
        let listed = || -> Vec<String> {
            let calls = daemon
                .seen()
                .into_iter()
                .filter(|call| call.method == "GET");
            let paths = calls.filter_map(|call| call.path.strip_prefix(tree).map(str::to_owned));
            paths.collect()
        };
        while !listed().iter().any(|path| path == last) {
            tokio::task::yield_now().await;
        }
        listed()
    }

    fn serve_listings(
        daemon: &FakeDaemon,
        directories: &[&str],
    ) {
        for directory in directories {
            daemon.ok(
                "GET",
                &format!("/v1/threads/hc/files/tree?path={directory}"),
                "[]",
            );
        }
    }

    type Move = (&'static str, &'static str, &'static [&'static str]);

    const MOVE_CASES: [Move; 2] = [
        ("src/a.rs", "lib/a.rs", &["src", "lib"]),
        ("src/a.rs", "src/b.rs", &["src"]),
    ];

    async fn listed_after_move((path, new_path, want): Move) -> Vec<String> {
        let (commands, daemon, _) = commands();
        daemon.ok("PATCH", "/v1/threads/hc/files", "{}");
        serve_listings(&daemon, want);
        commands.rename_file(path, new_path).unwrap();
        listed_after(&daemon, want.last().copied().unwrap_or_default()).await
    }

    #[test]
    fn a_move_lists_again_the_folder_it_left_and_the_one_it_entered() {
        let runtime = tokio::runtime::Builder::new_current_thread()
            .enable_all()
            .build()
            .unwrap();
        for case in MOVE_CASES {
            let listed = runtime.block_on(listed_after_move(case));
            assert_eq!(listed, case.2, "{}", case.1);
        }
    }

    #[tokio::test]
    async fn a_files_content_reaches_the_shell_and_a_refusal_is_said_under_its_title() {
        let (commands, daemon, said) = commands();
        daemon.ok(
            "GET",
            "/v1/documents/content?workspace=hc&path=a%20b.txt",
            r#"{"content":"hello","encoding":"utf-8"}"#,
        );
        commands.copy_file_content("a b.txt").unwrap();
        assert_eq!(
            until_said(&said, 1).await[0],
            Outcome::CopyText("hello".into())
        );
        commands.copy_file_content("missing").unwrap();
        let heard = until_said(&said, 2).await;
        assert!(
            matches!(&heard[1], Outcome::Refused { title, .. } if title == "Copy the file content")
        );
        daemon.answer(
            ("PATCH", "/v1/threads/hc/files"),
            409,
            r#"{"success":false,"error":"src/c is taken"}"#,
        );
        daemon.ok("GET", "/v1/threads/hc/files/tree?path=src", "[]");
        commands.rename_file("src/b", "src/c").unwrap();
        let refused = Outcome::Refused {
            title: "Rename failed".into(),
            reason: "src/c is taken".into(),
        };
        assert_eq!(until_said(&said, 3).await[2], refused);
    }

    #[tokio::test]
    async fn a_refused_drag_move_is_said_in_develops_move_failed_dialog() {
        let (commands, daemon, said) = commands();
        daemon.answer(
            ("PATCH", "/v1/threads/hc/files"),
            423,
            r#"{"success":false,"error":"workspace locked"}"#,
        );
        serve_listings(&daemon, &["src", "lib"]);
        commands.move_file("src/a.rs", "lib/a.rs").unwrap();
        let moved = until_seen(&daemon, "PATCH", "/v1/threads/hc/files").await;
        assert_eq!(
            moved,
            Some(json!({"path": "src/a.rs", "newPath": "lib/a.rs"}))
        );
        let alert = Outcome::Alert {
            title: "Move Failed".into(),
            message: "Failed to move a.rs: workspace locked".into(),
        };
        assert_eq!(until_said(&said, 1).await[0], alert);
    }
}
