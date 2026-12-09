use std::sync::Arc;

use crate::live::panel_loader;
use crate::sidebar_commands::SidebarCommands;

impl SidebarCommands {
    pub(in crate::sidebar_commands) fn toggle(
        &self,
        path: &str,
    ) {
        let follower = self.follower;
        let unfolded = self.hub.edit_view(|state| {
            let workspace = crate::reads::files::followed_workspace_id(state, follower).to_owned();
            let open = state
                .panels
                .following_mut(follower)?
                .expansions
                .toggle(&workspace, path);
            let chat = state.panels.chat_of(follower)?.to_owned();
            let listed = state.panels.chat(&chat)?.listings.contains_key(path);
            let client = state.client_of_chat(&chat)?;
            (open && !listed).then_some((chat, client))
        });
        let Some((chat, client)) = unfolded else {
            return;
        };
        let (hub, path) = (Arc::clone(&self.hub), path.to_owned());
        let outcome = Arc::clone(&self.outcome);
        self.handle.spawn(async move {
            panel_loader::load_reported(&hub, (&client, &outcome), (&chat, &path)).await;
        });
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Command, Sink as _};

    use super::*;
    use crate::live::Follower;
    use crate::test_support::{FakeDaemon, followed_commands, main_panel};

    fn commands() -> (SidebarCommands, Arc<FakeDaemon>) {
        followed_commands(Arc::new(|_| {}), &Arc::default())
    }

    async fn until_folder_listed(
        commands: &SidebarCommands,
        folder: &str,
    ) {
        while commands
            .hub
            .read(|state| !main_panel(state).listings.contains_key(folder))
        {
            tokio::task::yield_now().await;
        }
    }

    async fn until_listed(commands: &SidebarCommands) {
        while commands
            .hub
            .read(|state| main_panel(state).listings.is_empty())
        {
            tokio::task::yield_now().await;
        }
    }

    #[tokio::test]
    async fn unfolding_a_directory_lists_it_once() {
        let (commands, daemon) = commands();
        daemon.ok(
            "GET",
            "/v0/chats/hc/files/tree?path=src",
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
            "/v0/chats/hc/files/tree?path=.",
            r#"[{"name":"src","path":"src","type":"directory"}]"#,
        );
        daemon.ok(
            "GET",
            "/v0/chats/hc/files/tree?path=src",
            r#"[{"name":"m.rs","path":"src/m.rs","type":"file"}]"#,
        );
        commands
            .dispatch(Command::ToggleDirectory("src".into()))
            .unwrap();
        until_listed(&commands).await;
        commands
            .hub
            .edit(|state| state.panels.follow(Follower::MAIN, Some("bo".into())));
        commands
            .hub
            .edit(|state| state.panels.follow(Follower::MAIN, Some("hc".into())));
        panel_loader::followed_ask::ask(&commands.hub, (&commands.handle, &commands.outcome));
        until_folder_listed(&commands, "src").await;
        let rows = commands
            .hub
            .read(|state| crate::reads::files(state, Follower::MAIN));
        let paths: Vec<&str> = rows.iter().map(|row| row.path.as_str()).collect();
        assert_eq!(
            paths,
            ["src", "src/m.rs"],
            "develop keys open folders by workspace"
        );
    }
}
