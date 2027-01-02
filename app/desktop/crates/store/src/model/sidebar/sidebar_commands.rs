pub(crate) mod creation;
pub(crate) mod file;
mod file_changes;
mod file_commands;
mod file_done;
mod file_error;

pub use creation::env_template_file::{Overwrite, TemplateOutcome};
pub use file::fetching::Fetching;
pub use file_done::FileDone;
pub use file_error::FileError;

use std::sync::Arc;

use sidebar::{Command, Error, Sink};
use tokio::runtime::Handle;

use crate::model::live::Files;
use crate::model::live::Fleet;
use crate::model::live::Follower;
use crate::model::live::Hub;
use crate::model::live::Origin;
use crate::model::live::OutcomeSink;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::{execution::planner, execution::runner};
use crate::model::sidebar::reads::{host_of, shown};

#[derive(Clone)]
pub struct SidebarCommands {
    pub(crate) hub: Arc<Hub>,
    pub(crate) handle: Handle,
    pub(crate) outcome: OutcomeSink,
    pub(crate) fleet: Arc<Fleet>,
    pub(crate) files: Arc<dyn Files>,
    pub(crate) follower: Follower,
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
        self.fleet.steer(
            host.as_deref(),
            crate::model::live::StreamControl::Resubscribe,
        );
    }

    fn plan_and_run(
        &self,
        command: &Command,
    ) -> Result<(), Error> {
        let (plan, title) = self.hub.read(|state| {
            let plan = planner::plan((state, self.files.as_ref()), self.follower, command);
            (
                plan,
                crate::model::sidebar::plan::failure_title(state, command),
            )
        });
        let plan = plan.map_err(|error| refusal(title, &error))?;
        self.run(Ok(plan))
    }

    fn run(
        &self,
        plan: Result<Plan, PlanError>,
    ) -> Result<(), Error> {
        let origin = self.hub.read(|state| Origin::of(state, self.follower));
        let plan = plan.map_err(Error::from)?.asked_from(origin);
        let (hub, outcome) = (Arc::clone(&self.hub), Arc::clone(&self.outcome));
        let begun = runner::begin(&hub, plan);
        self.handle
            .spawn(async move { runner::end(&hub, begun, &outcome).await });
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
    use crate::model::live::Follower;
    use crate::model::live::Outcome;
    use crate::model::sidebar::reads::space_theme;
    use crate::store::Store;
    use crate::test_support::{
        FakeDaemon, followed_commands, local_store, local_store_on, paired_store, paired_store_on,
    };
    use daemonapi::Frame;
    use sidebar::{HostChoice as _, HostId, ProjectId, RowId};
    use tokio::sync::mpsc::{UnboundedReceiver, unbounded_channel};

    const OWNER_DELETE: &str = "/v1/spaces/p/threads/bo";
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

    #[tokio::test]
    async fn a_delete_refused_over_work_at_risk_returns_the_row_with_the_owners_reason() {
        let (commands, daemon, mut heard) = heard_commands();
        daemon.answer(("DELETE", OWNER_DELETE), 409, WORK_AT_RISK);
        commands
            .dispatch(Command::CommitRemoval(RowId::from("bo")))
            .unwrap();
        let refused = Outcome::RemovalRefused {
            row: RowId::from("bo"),
            reason: "delete would destroy work that exists nowhere else".into(),
        };
        assert_eq!(heard.recv().await, Some(refused));
    }

    #[tokio::test]
    async fn a_failed_delete_names_the_row_to_show_again() {
        let (commands, daemon, mut heard) = heard_commands();
        daemon.answer(("DELETE", OWNER_DELETE), 500, FAULT);
        commands
            .dispatch(Command::CommitRemoval(RowId::from("bo")))
            .unwrap();
        let refused = Outcome::RemovalRefused {
            row: RowId::from("bo"),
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

    #[tokio::test]
    async fn a_theme_shows_the_moment_it_is_sent_and_goes_back_with_the_reason() {
        let (commands, daemon, mut heard) = heard_commands();
        daemon.answer(("PATCH", "/v1/spaces/p"), 400, FAULT);
        let project = ProjectId::from("p");
        let worn = || commands.hub.read(|state| space_theme(state, &project));
        let chosen = Command::SetSpaceTheme {
            project: project.clone(),
            theme: "{}".into(),
        };
        commands.dispatch(chosen).unwrap();
        assert_eq!(worn().as_deref(), Some("{}"), "before any answer");
        let refused = Outcome::Refused {
            title: "Failed to change theme".into(),
            reason: "rig fault: injected 500".into(),
        };
        assert_eq!(heard.recv().await, Some(refused));
        assert_eq!(worn(), None, "back");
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
                r#"{{"t":"entity","scope":"spaces","kind":"space","id":"{id}","v":1,"data":{{"id":"{id}","name":"{id}"}}}}"#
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
        data.commands(Follower::MAIN).dispatch(chosen).unwrap();
    }

    fn view(
        data: &Store,
        host: &str,
    ) {
        let chosen = Command::SelectHost(HostId::from(host));
        data.commands(Follower::MAIN).dispatch(chosen).unwrap();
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
        let shown = data.view(Follower::MAIN).shown_host();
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
        view(&data, "box");
        let active = data.active_project().expect("the box's space");
        let draft = data.home_draft(&ProjectId::from(active.as_str()));
        assert_eq!(draft.map(|draft| draft.space), Some("y".into()));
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

    fn assert_all_refused(
        commands: &SidebarCommands,
        cases: [Command; 5],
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
            Command::OwnerAction {
                space: ProjectId::from("p"),
                folder: None,
                extension: "git".into(),
                action: "git.add-repo".into(),
                values: Box::new(sidebar::OwnerValues::Directory {
                    title: "T".into(),
                    submit: "S".into(),
                }),
            },
            Command::OpenFile("a".into()),
        ];
        assert_all_refused(&commands, cases);
        let failed = commands.dispatch(Command::CancelMove(RowId::from("ghost")));
        assert!(
            matches!(&failed, Err(Error::Failed { title, .. }) if title == "Cancel move"),
            "a command develop titles is refused under its title: {failed:?}"
        );
    }
}
