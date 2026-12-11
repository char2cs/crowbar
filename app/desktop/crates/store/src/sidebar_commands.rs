mod copy_name;
mod env_template_file;
mod file_changes;
mod file_collapse;
mod file_commands;
mod file_done;
mod file_error;
mod file_listing;
mod file_session;
mod file_upload;
mod new_entry;
mod viewed_commands;

pub use env_template_file::{Overwrite, TemplateOutcome};
pub use file_done::FileDone;
pub use file_error::FileError;
pub use viewed_commands::ViewedMarks;

use std::sync::Arc;

use sidebar::{Command, Error, Sink};
use tokio::runtime::Handle;

use crate::live::Files;
use crate::live::Fleet;
use crate::live::Hub;
use crate::live::OutcomeSink;
use crate::live::PlanError;
use crate::live::State;
use crate::plan::Plan;
use crate::reads::{active_project, host_of, shown};
use crate::{
    live::panel_loader,
    plan::{create as plan_create, planner, runner},
};

#[derive(Clone)]
pub struct SidebarCommands {
    pub(crate) hub: Arc<Hub>,
    pub(crate) handle: Handle,
    pub(crate) outcome: OutcomeSink,
    pub(crate) fleet: Arc<Fleet>,
    pub(crate) files: Arc<dyn Files>,
}

impl std::fmt::Debug for SidebarCommands {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("SidebarCommands")
            .finish_non_exhaustive()
    }
}

fn choose_on_its_host(
    state: &mut State,
    project: &str,
) {
    let holder = host_of(state, project).or_else(|| shown(state));
    let Some(host) = holder.map(|slot| slot.spec.id.clone()) else {
        return;
    };
    state.visiting = None;
    state.spaces.show_host(&host);
    state.spaces.choose(&host, project);
}

impl SidebarCommands {
    fn select_host(
        &self,
        host: &str,
    ) {
        self.hub.edit_view(|state| {
            state.visiting = None;
            state.spaces.show_host(host);
        });
    }

    fn select_project(
        &self,
        project: &str,
    ) {
        self.hub
            .edit_view(|state| choose_on_its_host(state, project));
    }

    fn retry(
        &self,
        project: &str,
    ) {
        let host = self
            .hub
            .read(|state| host_of(state, project).map(|slot| slot.spec.id.clone()));
        self.fleet
            .steer(host.as_deref(), crate::live::StreamControl::Resubscribe);
    }

    fn toggle(
        &self,
        path: &str,
    ) {
        let (open, listed, chat, client) = self.hub.edit_view(|state| {
            let workspace = crate::reads::files::followed_workspace_id(state).to_owned();
            let open = state.panels.expansions.toggle(&workspace, path);
            let chat = state.panels.chat.clone();
            let client = chat.as_deref().and_then(|chat| state.client_of_chat(chat));
            (open, state.panels.listings.contains_key(path), chat, client)
        });
        let (Some(chat), Some(client)) = (chat, client) else {
            return;
        };
        if !open || listed {
            return;
        }
        let (hub, path) = (Arc::clone(&self.hub), path.to_owned());
        let outcome = Arc::clone(&self.outcome);
        self.handle.spawn(async move {
            panel_loader::load_reported(&hub, (&client, &outcome), (&chat, &path)).await;
        });
    }

    pub fn import_repo(
        &self,
        (path, name): (&str, &str),
    ) -> Result<(), Error> {
        let plan = self.hub.read(|state| {
            let project = active_project(state);
            plan_create::repo(state, project.as_ref(), (path, name))
        });
        self.run(plan)
    }

    fn plan_and_run(
        &self,
        command: &Command,
    ) -> Result<(), Error> {
        let (plan, title) = self.hub.read(|state| {
            let plan = planner::plan((state, self.files.as_ref()), command);
            (plan, crate::plan::failure_title(state, command))
        });
        let plan = plan.map_err(|error| refusal(title, &error))?;
        self.run(Ok(plan))
    }

    fn run(
        &self,
        plan: Result<Plan, PlanError>,
    ) -> Result<(), Error> {
        let plan = plan.map_err(Error::from)?;
        let (hub, outcome) = (Arc::clone(&self.hub), Arc::clone(&self.outcome));
        self.handle
            .spawn(async move { runner::run(&hub, plan, &outcome).await });
        Ok(())
    }
}

fn refusal(
    title: Option<String>,
    error: &PlanError,
) -> Error {
    let reason = error.to_string();
    let Some(title) = title else {
        return Error::Refused { reason };
    };
    Error::Failed { title, reason }
}

impl Sink for SidebarCommands {
    fn dispatch(
        &self,
        command: Command,
    ) -> Result<(), Error> {
        match &command {
            Command::SelectHost(host) => self.select_host(host.as_str()),
            Command::RetryHost(host) => self.fleet.redial(host.as_str()),
            Command::SelectProject(project) => self.select_project(project.as_str()),
            Command::RetryChats(project) => self.retry(project.as_str()),
            Command::ToggleDirectory(path) => self.toggle(path),
            Command::SetFilesViewed { files } => self.set_followed_viewed(files),
            other => {
                return self
                    .file_command(other)
                    .unwrap_or_else(|| self.plan_and_run(other));
            },
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::live::Outcome;
    use crate::store::Store;
    use crate::test_support::{
        FakeDaemon, followed_commands, local_store, local_store_on, paired_store, paired_store_on,
    };
    use daemonapi::Frame;
    use sidebar::{HostChoice as _, HostId, ProjectId, RowId, WorkAtRisk};
    use tokio::sync::mpsc::{UnboundedReceiver, unbounded_channel};

    const OWNER_DELETE: &str = "/v0/projects/p/repos/r/chats/bo";
    const WORK_AT_RISK: &str = r#"{"success":false,"error":"delete would destroy work that exists nowhere else","code":"work_at_risk","data":{"workAtRisk":[{"workspaceId":"b","branch":"feat","uncommittedFiles":0,"unmergedCommits":1}]}}"#;
    const FAULT: &str = r#"{"success":false,"error":"rig fault: injected 500"}"#;

    fn commands() -> (SidebarCommands, Arc<FakeDaemon>) {
        followed_commands(Arc::new(|_| {}), &Arc::default())
    }

    fn heard_commands() -> (SidebarCommands, Arc<FakeDaemon>, UnboundedReceiver<Outcome>) {
        let (send, heard) = unbounded_channel();
        let outcome: OutcomeSink = Arc::new(move |outcome| send.send(outcome).unwrap());
        let (commands, daemon) = followed_commands(outcome, &Arc::default());
        (commands, daemon, heard)
    }

    fn consents(daemon: &FakeDaemon) -> Vec<bool> {
        let consent = |headers: &[(String, String)]| {
            headers
                .iter()
                .any(|(name, _)| name == "crowbar-discard-work")
        };
        daemon
            .seen()
            .iter()
            .filter(|call| call.method == "DELETE" && call.path == OWNER_DELETE)
            .map(|call| consent(&call.headers))
            .collect()
    }

    async fn until_deleted(
        daemon: &FakeDaemon,
        count: usize,
    ) {
        while consents(daemon).len() < count {
            tokio::task::yield_now().await;
        }
    }

    fn unmerged_feat() -> WorkAtRisk {
        WorkAtRisk {
            branch: "feat".into(),
            uncommitted_files: 0,
            unmerged_commits: 1,
        }
    }

    #[tokio::test]
    async fn a_delete_refused_over_work_at_risk_asks_and_only_the_answer_consents() {
        let (commands, daemon, mut heard) = heard_commands();
        daemon.answer(("DELETE", OWNER_DELETE), 409, WORK_AT_RISK);
        let workspace = RowId::from("b");
        commands
            .dispatch(Command::CommitRemoval(workspace.clone()))
            .unwrap();
        let asked = Outcome::WorkAtRisk {
            row: workspace.clone(),
            at_risk: vec![unmerged_feat()],
        };
        assert_eq!(heard.recv().await, Some(asked), "asks naming the work");
        daemon.ok("DELETE", OWNER_DELETE, "[]");
        commands
            .dispatch(Command::RemoveDiscardingWork(workspace))
            .unwrap();
        until_deleted(&daemon, 2).await;
        assert_eq!(
            consents(&daemon),
            [false, true],
            "consent only on the resend"
        );
    }

    #[tokio::test]
    async fn a_failed_delete_names_the_row_to_show_again() {
        let (commands, daemon, mut heard) = heard_commands();
        daemon.answer(("DELETE", OWNER_DELETE), 500, FAULT);
        commands
            .dispatch(Command::CommitRemoval(RowId::from("b")))
            .unwrap();
        let refused = Outcome::RemovalRefused {
            row: RowId::from("b"),
            reason: "rig fault: injected 500".into(),
        };
        assert_eq!(heard.recv().await, Some(refused));
    }

    #[tokio::test]
    async fn a_delete_whose_cascade_took_unselected_chats_names_them() {
        let (commands, daemon, mut heard) = heard_commands();
        let answer = r#"{"takenChatIds":["bo","t","hc"]}"#;
        daemon.ok("DELETE", OWNER_DELETE, answer);
        commands
            .dispatch(Command::CommitRemoval(RowId::from("bo")))
            .unwrap();
        let named = Outcome::AlsoRemoved {
            titles: vec!["Hello".into()],
        };
        assert_eq!(
            heard.recv().await,
            Some(named),
            "only the home chat was not selected"
        );
    }

    async fn until_folder_listed(
        commands: &SidebarCommands,
        folder: &str,
    ) {
        while commands
            .hub
            .read(|state| !state.panels.listings.contains_key(folder))
        {
            tokio::task::yield_now().await;
        }
    }

    async fn until_listed(commands: &SidebarCommands) {
        while commands.hub.read(|state| state.panels.listings.is_empty()) {
            tokio::task::yield_now().await;
        }
    }

    fn list(
        data: &Store,
        spaces: &[&str],
    ) {
        list_on(data, "local", spaces);
    }

    fn list_on(
        data: &Store,
        host: &str,
        spaces: &[&str],
    ) {
        for id in spaces {
            let space = format!(
                r#"{{"t":"entity","scope":"spaces","kind":"project","id":"{id}","v":1,"data":{{"id":"{id}","name":"{id}"}}}}"#
            );
            let frame = Frame::decode(&space).unwrap();
            data.hub.edit(|state| state.apply(host, frame));
        }
    }

    fn choose(
        data: &Store,
        space: &str,
    ) {
        let chosen = Command::SelectProject(ProjectId::from(space));
        data.commands().dispatch(chosen).unwrap();
    }

    fn view(
        data: &Store,
        host: &str,
    ) {
        let chosen = Command::SelectHost(HostId::from(host));
        data.commands().dispatch(chosen).unwrap();
    }

    #[tokio::test]
    async fn selecting_the_shown_host_again_keeps_the_space() {
        let data = local_store(1);
        list(&data, &["a", "b"]);
        assert_eq!(data.active_project().as_deref(), Some("a"));
        choose(&data, "b");
        view(&data, "local");
        assert_eq!(data.active_project().as_deref(), Some("b"));
    }

    #[tokio::test]
    async fn each_host_keeps_its_own_space() {
        let data = paired_store("box");
        list(&data, &["a", "b"]);
        choose(&data, "b");
        view(&data, "box");
        assert_eq!(data.active_project(), None, "the box lists no space");
        view(&data, "local");
        assert_eq!(data.active_project().as_deref(), Some("b"));
    }

    fn seen(data: &Store) -> (Option<String>, Option<String>) {
        (data.active_project(), data.chosen_project())
    }

    #[tokio::test]
    async fn a_visited_space_is_shown_without_being_chosen_until_one_is_picked() {
        let data = paired_store("box");
        list(&data, &["a", "b"]);
        list_on(&data, "box", &["y"]);
        let held = |active: &str, chosen: &str| (Some(active.into()), Some(chosen.into()));
        data.visit(Some("y"));
        assert_eq!(seen(&data), held("y", "a"), "visited");
        let shown = data.view().shown_host();
        assert_eq!(shown, Some(HostId::from("box")), "and its host");
        choose(&data, "a");
        assert_eq!(seen(&data), held("a", "a"), "a pick ends the visit");
        data.visit(Some("y"));
        view(&data, "local");
        assert_eq!(seen(&data), held("a", "a"), "so does a host pick");
        data.visit(Some("gone"));
        assert_eq!(seen(&data), held("a", "a"), "an unlisted space");
    }

    #[tokio::test]
    async fn choosing_a_space_of_another_host_shows_that_host_and_keeps_this_ones_space() {
        let data = paired_store("box");
        list(&data, &["a", "b"]);
        list_on(&data, "box", &["y", "z"]);
        choose(&data, "b");
        choose(&data, "z");
        assert_eq!(data.active_project().as_deref(), Some("z"), "its host");
        view(&data, "local");
        assert_eq!(data.active_project().as_deref(), Some("b"), "kept");
    }

    #[tokio::test]
    async fn a_selected_host_offers_its_own_space_to_compose_in_and_one_without_space_offers_none()
    {
        let data = paired_store("box");
        list(&data, &["a"]);
        list_on(&data, "box", &["y"]);
        let home = r#"{"t":"entity","scope":"spaces","kind":"workspace","id":"yw","v":1,"data":{"id":"yw","projectId":"y"}}"#;
        let frame = Frame::decode(home).unwrap();
        data.hub.edit(|state| state.apply("box", frame));
        view(&data, "box");
        let active = data.active_project().expect("the box's space");
        let draft = data.home_draft(&ProjectId::from(active.as_str()));
        assert_eq!(draft.map(|draft| draft.workspace), Some("yw".into()));
        let empty = paired_store("far");
        view(&empty, "far");
        assert_eq!(empty.active_project(), None);
    }

    #[tokio::test]
    async fn the_chosen_space_comes_back_after_a_relaunch_once_it_is_listed() {
        let files = Arc::default();
        let data = local_store_on(&files);
        list(&data, &["a", "b"]);
        choose(&data, "b");
        drop(data);
        let next = local_store_on(&files);
        list(&next, &["a"]);
        assert_eq!(next.active_project().as_deref(), Some("a"), "not yet");
        list(&next, &["b"]);
        assert_eq!(next.active_project().as_deref(), Some("b"));
    }

    #[tokio::test]
    async fn a_paired_host_and_its_space_are_shown_again_after_a_relaunch() {
        let files = Arc::default();
        let data = paired_store_on("box", &files);
        view(&data, "box");
        list_on(&data, "box", &["y", "z"]);
        choose(&data, "z");
        drop(data);
        let next = paired_store_on("box", &files);
        list_on(&next, "box", &["y", "z"]);
        assert_eq!(next.active_project().as_deref(), Some("z"));
    }

    #[tokio::test]
    async fn unfolding_a_directory_lists_it_once() {
        let (commands, daemon) = commands();
        daemon.ok(
            "GET",
            "/v1/threads/hc/files/tree?path=src",
            r#"[{"name":"m.rs","path":"src/m.rs","type":"file"}]"#,
        );
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        until_listed(&commands).await;
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        let listed = daemon
            .seen()
            .iter()
            .filter(|call| call.path.contains("path=src"))
            .count();
        assert_eq!(listed, 1);
    }

    #[tokio::test]
    async fn a_folder_opened_in_a_workspace_is_open_again_when_its_chat_is_followed_back() {
        let (commands, daemon) = commands();
        daemon.ok(
            "GET",
            "/v1/threads/hc/files/tree?path=.",
            r#"[{"name":"src","path":"src","type":"directory"}]"#,
        );
        daemon.ok(
            "GET",
            "/v1/threads/hc/files/tree?path=src",
            r#"[{"name":"m.rs","path":"src/m.rs","type":"file"}]"#,
        );
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        until_listed(&commands).await;
        commands
            .hub
            .edit(|state| state.panels.follow(Some("bo".into())));
        commands
            .hub
            .edit(|state| state.panels.follow(Some("hc".into())));
        panel_loader::followed_ask::ask(&commands.hub, (&commands.handle, &commands.outcome));
        until_folder_listed(&commands, "src").await;
        let rows = commands.hub.read(crate::reads::files);
        let paths: Vec<&str> = rows.iter().map(|row| row.path.as_str()).collect();
        assert_eq!(
            paths,
            ["src", "src/m.rs"],
            "develop keys open folders by workspace"
        );
    }

    fn assert_all_refused(
        commands: &SidebarCommands,
        cases: [Command; 6],
    ) {
        for command in cases {
            assert!(commands.dispatch(command).is_err());
        }
    }

    #[tokio::test]
    async fn the_shells_own_commands_are_refused() {
        let (commands, _) = commands();
        let cases = [
            Command::OpenSettings,
            Command::OpenHostSettings(HostId::from("local")),
            Command::OpenRow(RowId::from("r")),
            Command::ImportRepo,
            Command::ImportBranches(RowId::from("r")),
            Command::OpenFile("a".into()),
        ];
        assert_all_refused(&commands, cases);
        let failed = commands.dispatch(Command::Lock(RowId::from("ghost")));
        assert!(
            matches!(&failed, Err(Error::Failed { title, .. }) if title == "Failed to update lock"),
            "a command develop titles is refused under its title: {failed:?}"
        );
    }
}
