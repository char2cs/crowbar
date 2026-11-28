use sidebar::Mark;

use crate::Store;
use crate::live::{ChatRecord, Entities, RepoRecord, State};
use crate::reads::space_icons;
use crate::rows::project::picture;

impl Store {
    /// The logo the chat's tab wears: its repository's, else its space's.
    #[must_use]
    pub fn chat_mark(
        &self,
        chat: &str,
    ) -> Option<Mark> {
        self.hub.read(|state| of(state, chat))
    }
}

fn of(
    state: &State,
    chat: &str,
) -> Option<Mark> {
    let (store, record) = state
        .hosts
        .iter()
        .find_map(|slot| Some((&slot.store, slot.store.chats.get(chat)?)))?;
    repo_of(store, record)
        .map(|repo| picture(repo, &state.icons))
        .or_else(|| space_mark(state, store, &record.project_id))
}

fn repo_of<'a>(
    store: &'a Entities,
    record: &ChatRecord,
) -> Option<&'a RepoRecord> {
    let workspace = store.workspaces.get(&record.workspace_id);
    let named = [Some(&record.repo_id), workspace.map(|ws| &ws.repo_id)];
    let id = named.into_iter().flatten().find(|id| !id.is_empty())?;
    store.repos.get(id)
}

fn space_mark(
    state: &State,
    store: &Entities,
    project: &str,
) -> Option<Mark> {
    let record = store.projects.get(project)?;
    Some(space_icons::mark(state, record)).filter(|mark| *mark != Mark::Fallback)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{state, store_of};

    const ENTITIES: [(&str, &str, &str); 11] = [
        (
            "project",
            "p",
            r#"{"id":"p","name":"A","avatarEmoji":"🌲"}"#,
        ),
        ("project", "bare", r#"{"id":"bare","name":"B"}"#),
        (
            "repo",
            "r",
            r#"{"id":"r","projectId":"p","name":"crowbar","avatarEmoji":"🦀"}"#,
        ),
        (
            "repo",
            "plain",
            r#"{"id":"plain","projectId":"p","name":"quiver","avatarColor":"avatar-rose"}"#,
        ),
        (
            "workspace",
            "w",
            r#"{"id":"w","projectId":"p","repoId":"r"}"#,
        ),
        (
            "chat",
            "own",
            r#"{"id":"own","projectId":"p","repoId":"plain","workspaceId":"w"}"#,
        ),
        (
            "chat",
            "ofworkspace",
            r#"{"id":"ofworkspace","projectId":"p","workspaceId":"w"}"#,
        ),
        ("chat", "home", r#"{"id":"home","projectId":"p"}"#),
        (
            "chat",
            "unheld",
            r#"{"id":"unheld","projectId":"p","repoId":"gone"}"#,
        ),
        ("chat", "nothing", r#"{"id":"nothing","projectId":"bare"}"#),
        ("chat", "nowhere", r#"{"id":"nowhere"}"#),
    ];

    type Case = (&'static str, Option<Mark>);

    fn cases() -> [Case; 7] {
        let letter = Mark::Letter {
            letter: 'Q',
            tint: sidebar::AvatarTint::Rose,
        };
        let emoji = |text: &str| Some(Mark::Emoji(text.into()));
        [
            ("own", Some(letter)),
            ("ofworkspace", emoji("🦀")),
            ("home", emoji("🌲")),
            ("unheld", emoji("🌲")),
            ("nothing", None),
            ("nowhere", None),
            ("missing", None),
        ]
    }

    #[test]
    fn a_chats_mark_is_its_repo_logo_then_its_space_logo_then_none() {
        let (mut state, _) = state();
        state.hosts[0].store = store_of(&ENTITIES);
        for (chat, expected) in cases() {
            assert_eq!(of(&state, chat), expected, "{chat}");
        }
    }
}
