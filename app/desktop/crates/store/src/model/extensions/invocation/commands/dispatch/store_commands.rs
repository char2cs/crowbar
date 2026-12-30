use std::sync::Arc;

use keymap::ExtensionCommand;

use crate::extensions::ActionOrigin;
use crate::extensions::declaration::declared::command::command_decl::CommandDecl;
use crate::extensions::invocation::actions::action_call::ActionCall;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;
use crate::extensions::invocation::commands::dispatch::keymap_commands;
use crate::model::live::thread_folder::owned_folder;
use crate::model::live::{Follower, HostSlot, Origin, State, chat_project};
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::execution::outcome::follow_up::Followed;
use crate::model::sidebar::plan::{Plan, execution::runner};
use crate::model::sidebar::reads::{active_project, file::files, host_of};
use crate::store::Store;

impl Store {
    pub fn extension_commands(&self) -> Vec<ExtensionCommand> {
        self.hub.read(listed)
    }

    pub fn run_extension_command(
        &self,
        extension: &str,
        command: &str,
        window: (Follower, &str),
    ) -> bool {
        let Some(plan) = self
            .hub
            .read(|state| plan_of(state, window, (extension, command)))
        else {
            return false;
        };
        let (hub, outcome) = (Arc::clone(&self.hub), Arc::clone(&self.commands.outcome));
        self.commands
            .handle
            .spawn(async move { runner::run(&hub, plan, &outcome).await });
        true
    }
}

fn space_host(state: &State) -> Option<&HostSlot> {
    let project = active_project(state)?;
    host_of(state, project.as_str())
}

fn space_of(
    state: &State,
    (follower, tab_space): (Follower, &str),
) -> Option<String> {
    let thread = files::followed_thread(state, follower);
    let named = Some(tab_space.to_owned()).filter(|space| !space.is_empty());
    chat_project::of(state, thread)
        .or(named)
        .or_else(|| active_project(state).map(|project| project.as_str().to_owned()))
}

fn listed(state: &State) -> Vec<ExtensionCommand> {
    let Some(slot) = space_host(state) else {
        return Vec::new();
    };
    keymap_commands::listed(&slot.extensions.rows(), &slot.extensions.entries())
}

fn target_of(
    state: &State,
    (follower, space): (Follower, String),
) -> (ActionTarget, Option<String>) {
    let thread = Some(files::followed_thread(state, follower)).filter(|id| !id.is_empty());
    let owned =
        thread.and_then(|id| owned_folder(&files::host_of_followed(state, follower)?.store, id));
    let target = ActionTarget {
        space: Some(space),
        folder: owned.map(|folder| folder.id.clone()),
        thread: thread.map(str::to_owned),
    };
    (target, owned.map(|folder| folder.owner.clone()))
}

fn posts(decl: &CommandDecl) -> bool {
    decl.opens
        .as_ref()
        .is_none_or(|opens| opens.shell().is_some())
}

fn plan_of(
    state: &State,
    window: (Follower, &str),
    (extension, command): (&str, &str),
) -> Option<Plan> {
    let space = space_of(state, window)?;
    let slot = host_of(state, &space)?;
    let entries = slot.extensions.entries();
    let decl = entries
        .iter()
        .find(|entry| entry.id == extension)?
        .commands
        .iter()
        .find(|decl| decl.id == command)?;
    if !posts(decl) {
        return None;
    }
    let (target, stands_under) = target_of(state, (window.0, space));
    if !decl
        .when
        .admits(&target, stands_under.as_deref(), extension)
    {
        return None;
    }
    let followed = Followed::new(extension, target.space.as_deref());
    let call = ActionCall {
        origin: ActionOrigin::User,
        extension: extension.to_owned(),
        action: command.to_owned(),
        values: None,
        target,
        operation: None,
        consent: None,
        resume_consent: None,
    };
    let failure = format!("Failed to run {command}");
    let plan = Plan::of(&slot.spec.id, vec![call.call()])
        .then(After::FollowUp(followed))
        .asked_from(Origin::of(state, window.0));
    Some(plan.failing_as(Some(failure)))
}

#[cfg(test)]
mod tests {
    use daemonapi::FakeDaemon;
    use serde_json::{Value, json};

    use super::*;
    use crate::test_support::state;

    const GIT: &str = "git";
    const SHOW_CHANGES: &str = "git.showChanges";
    const SYNC: &str = "git.sync";
    const PRUNE: &str = "git.prune";
    const OWN: &str = "git.own";
    const TERMINAL: &str = "git.terminal";
    const MAIN_WINDOW: (Follower, &str) = (Follower::MAIN, "");
    const CASES: [(&str, &str); 2] = [(GIT, "git.ghost"), ("dw", SYNC)];

    fn command(
        id: &str,
        when: &str,
    ) -> Value {
        json!({"id": id, "when": [when]})
    }

    fn contributions() -> Value {
        let mut show = command(SHOW_CHANGES, "space");
        show["keybinding"] = json!("mod+3");
        show["opens"] = json!({"sidebar": "changes"});
        let mut terminal = command(TERMINAL, "space");
        terminal["opens"] = json!({"command": "tabs.newTerminal"});
        let commands = [
            show,
            command(SYNC, "thread"),
            command(PRUNE, "folder"),
            command(OWN, "own-thread"),
            terminal,
        ];
        json!({"extensions": [{"id": GIT, "name": "Git", "commands": commands}]})
    }

    fn records() -> Value {
        json!({
            "extensions": [{"id": GIT, "desired": "enabled", "state": "running", "version": "1"}],
            "safeMode": {"active": false, "blamed": []},
        })
    }

    fn serve(
        daemon: &FakeDaemon,
        answers: &[(&str, String)],
    ) {
        for (path, body) in answers {
            daemon.ok("GET", path, body);
        }
    }

    async fn with_git() -> State {
        let (state, daemon) = state();
        let answers = [
            ("/v1/extensions/contributions", contributions().to_string()),
            ("/v1/extensions", records().to_string()),
            ("/v1/permissions", "[]".to_owned()),
            ("/v1/settings", "[]".to_owned()),
        ];
        serve(&daemon, &answers);
        state.hosts[0]
            .extensions
            .connect()
            .await
            .expect("connected");
        state
    }

    fn body_of(plan: &Plan) -> Value {
        plan.calls[0].body.clone().unwrap_or_default()
    }

    fn plan_for(
        state: &State,
        command: &str,
    ) -> Option<Plan> {
        plan_of(state, MAIN_WINDOW, (GIT, command))
    }

    #[tokio::test]
    async fn the_space_hosts_enabled_commands_are_listed_for_the_keymap() {
        let state = with_git().await;
        let ids: Vec<String> = listed(&state)
            .into_iter()
            .map(|command| command.id)
            .collect();
        assert_eq!(ids, [SHOW_CHANGES, SYNC, PRUNE, OWN, TERMINAL]);
    }

    #[tokio::test]
    async fn a_plain_command_posts_its_action_with_the_active_surfaces_context() {
        let mut state = with_git().await;
        let active = active_project(&state).map(|project| project.as_str().to_owned());
        let space = plan_for(&state, SHOW_CHANGES).expect("a space command needs only a space");
        assert_eq!(space.host, "local");
        assert_eq!(space.calls[0].path, "/v1/ext/git/action");
        assert_eq!(
            body_of(&space),
            json!({"id": SHOW_CHANGES, "origin": "user", "spaceId": active})
        );
        assert!(plan_for(&state, SYNC).is_none(), "no thread is followed");
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let thread = plan_for(&state, SYNC).expect("a followed thread");
        assert_eq!(body_of(&thread)["threadId"], "hc");
        assert_eq!(body_of(&thread)["origin"], "user");
        assert_eq!(thread.failure.as_deref(), Some("Failed to run git.sync"));
        assert!(plan_for(&state, PRUNE).is_none(), "no folder of its own");
        state.panels.follow(Follower::MAIN, Some("bo".into()));
        let folder = plan_for(&state, PRUNE).expect("the followed thread's folder");
        assert_eq!(body_of(&folder)["folderId"], "b");
    }

    #[tokio::test]
    async fn an_own_thread_command_runs_only_in_a_thread_under_a_row_of_its_extension() {
        let mut state = with_git().await;
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        assert!(plan_for(&state, OWN).is_none(), "under no row of git");
        state.panels.follow(Follower::MAIN, Some("bo".into()));
        assert!(plan_for(&state, OWN).is_some(), "under a row of git");
    }

    #[tokio::test]
    async fn a_command_that_opens_one_of_crowbars_own_never_calls_the_extension() {
        let state = with_git().await;
        assert!(plan_for(&state, TERMINAL).is_none());
    }

    fn assert_unplanned(state: &State) {
        for asked in CASES {
            assert!(plan_of(state, MAIN_WINDOW, asked).is_none(), "{asked:?}");
        }
    }

    #[tokio::test]
    async fn what_a_command_answers_is_followed_in_the_space_it_ran_in() {
        let mut state = with_git().await;
        let space = active_project(&state).map(|project| project.as_str().to_owned());
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let after = [SHOW_CHANGES, SYNC]
            .map(|command| plan_for(&state, command).expect("a planned command").after);
        let origin = Origin::of(&state, Follower::MAIN);
        let followed = After::FollowUp(Followed::new(GIT, space.as_deref()).asked_from(origin));
        assert_eq!(after, [followed.clone(), followed]);
    }

    #[tokio::test]
    async fn a_command_from_another_window_is_planned_in_the_space_of_that_window() {
        let mut state = with_git().await;
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let window = state.panels.add();
        let of_its_tab = plan_of(&state, (window, "p"), (GIT, SHOW_CHANGES)).expect("planned");
        assert_eq!(body_of(&of_its_tab)["spaceId"], "p", "no thread: its tab's");
        state.panels.follow(window, Some("bo".into()));
        let of_its_thread = plan_of(&state, (window, ""), (GIT, SYNC)).expect("planned");
        assert_eq!(body_of(&of_its_thread)["threadId"], "bo");
    }

    #[test]
    fn only_a_command_the_shell_cannot_open_is_left_unplanned() {
        let cases = [
            (json!({}), true),
            (json!({"opens": {"sidebar": "changes"}}), true),
            (json!({"opens": {"command": "tabs.openFile"}}), false),
        ];
        for (declared, runs) in cases {
            let mut value = json!({"id": "git.x", "when": ["space"]});
            value
                .as_object_mut()
                .expect("an object")
                .extend(declared.as_object().expect("an object").clone());
            let decl: CommandDecl = serde_json::from_value(value).expect("a command");
            assert_eq!(posts(&decl), runs, "{declared}");
        }
    }

    #[tokio::test]
    async fn an_unknown_command_or_extension_plans_nothing() {
        let state = with_git().await;
        assert_unplanned(&state);
    }
}
