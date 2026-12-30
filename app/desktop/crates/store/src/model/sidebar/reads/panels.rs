use sidebar::{ExtensionPanel, PanelContext, PanelEntry};

use crate::extensions::SidebarPanelView;
use crate::model::live::Entities;
use crate::model::live::Follower;
use crate::model::live::State;
use crate::model::live::owner_slot;
use crate::model::live::thread_folder::owned_folder;
use crate::model::sidebar::reads::file::files;
use crate::model::sidebar::reads::shown;

const MAX_DEPTH: usize = 64;

pub(crate) fn panels(
    state: &State,
    follower: Follower,
) -> Vec<PanelEntry> {
    let Some(slot) = files::host_of_followed(state, follower).or_else(|| shown(state)) else {
        return Vec::new();
    };
    let listed = SidebarPanelView::listed(&slot.extensions.rows(), &slot.extensions.entries());
    let thread = files::followed_thread(state, follower);
    listed
        .into_iter()
        .filter(|view| offered(&slot.store, thread, view))
        .map(|view| {
            PanelEntry::new(
                ExtensionPanel::new(view.extension, view.id),
                view.title,
                view.icon,
                view.entry,
            )
        })
        .collect()
}

fn offered(
    store: &Entities,
    thread: &str,
    view: &SidebarPanelView,
) -> bool {
    match view.when.as_str() {
        "thread" => store.threads.get(thread).is_some(),
        "folder" => in_folder_of(store, thread, &view.extension),
        _ => true,
    }
}

fn in_folder_of(
    store: &Entities,
    thread: &str,
    extension: &str,
) -> bool {
    let nearest = owned_folder(store, thread);
    let above = std::iter::successors(nearest, |at| store.folders.get(&at.parent_id));
    above
        .take(MAX_DEPTH)
        .any(|folder| folder.owner == extension)
}

pub(crate) fn panel_context(
    state: &State,
    follower: Follower,
) -> PanelContext {
    PanelContext {
        thread_id: state
            .panels
            .chat_of(follower)
            .and_then(owner_slot::thread_of)
            .map(str::to_owned),
        folder_id: followed_folder(state, follower),
    }
}

fn followed_folder(
    state: &State,
    follower: Follower,
) -> Option<String> {
    let store = &files::host_of_followed(state, follower)?.store;
    owned_folder(store, files::followed_thread(state, follower)).map(|folder| folder.id.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{seed_row, state};

    fn titles(state: &State) -> Vec<String> {
        assert_eq!(
            panel_context(state, Follower::MAIN),
            PanelContext::default()
        );
        panels(state, Follower::MAIN)
            .into_iter()
            .map(|entry| entry.title)
            .collect()
    }

    #[tokio::test]
    async fn the_shown_host_lists_its_panels_before_any_thread_is_open() {
        let (with_git, extensions) = crate::test_support::git_owned_state();
        extensions.connect().await.unwrap();
        assert_eq!(titles(&with_git), [""; 0], "no repository yet");
        assert_eq!(titles(&state().0), [""; 0]);
    }

    const HELD: [&str; 5] = [
        r#"{"t":"entity","scope":"space:p","kind":"folder","id":"r","v":1,"data":{"id":"r","spaceId":"p","owner":"git"}}"#,
        r#"{"t":"entity","scope":"space:p","kind":"folder","id":"o","v":1,"data":{"id":"o","spaceId":"p","owner":"dw"}}"#,
        r#"{"t":"entity","scope":"space:p","kind":"thread","id":"in","v":1,"data":{"thread":"in","spaceId":"p","folderId":"r"}}"#,
        r#"{"t":"entity","scope":"space:p","kind":"thread","id":"else","v":1,"data":{"thread":"else","spaceId":"p","folderId":"o"}}"#,
        r#"{"t":"entity","scope":"space:p","kind":"thread","id":"loose","v":1,"data":{"thread":"loose","spaceId":"p"}}"#,
    ];

    const CASES: [(&str, usize); 3] = [("in", 1), ("else", 0), ("loose", 0)];

    fn apply(
        state: &mut State,
        frame: &str,
    ) {
        state.apply("local", daemonapi::Frame::decode(frame).unwrap());
    }

    fn assert_listed(state: &mut State) {
        for (thread, offered) in CASES {
            state.panels.follow(Follower::MAIN, Some(thread.into()));
            assert_eq!(panels(state, Follower::MAIN).len(), offered, "{thread}");
        }
    }

    #[test]
    fn a_followed_row_is_no_thread_to_an_extension_s_panel() {
        let (mut state, _) = state();
        seed_row(&mut state, ("r", ""));
        state.panels.follow(Follower::MAIN, Some("row:p:r".into()));
        assert_eq!(panel_context(&state, Follower::MAIN).thread_id, None);
    }

    #[tokio::test]
    async fn a_panel_for_folders_shows_only_on_a_thread_inside_one_of_its_extension() {
        let (mut state, extensions) = crate::test_support::git_owned_state();
        extensions.connect().await.unwrap();
        let applied = HELD.map(|frame| apply(&mut state, frame));
        assert_eq!(applied.len(), HELD.len());
        assert_listed(&mut state);
    }

    #[test]
    fn the_context_is_the_followed_thread_and_its_owned_folder() {
        let (mut state, _) = state();
        let window = state.panels.add();
        state.panels.follow(Follower::MAIN, Some("bo".into()));
        state.panels.follow(window, Some("rdo".into()));
        let found = [Follower::MAIN, window].map(|follower| {
            let context = panel_context(&state, follower);
            (context.thread_id, context.folder_id)
        });
        let held = |thread: &str, folder: &str| (Some(thread.into()), Some(folder.into()));
        assert_eq!(found, [held("bo", "b"), held("rdo", "r")], "each its own");
    }
}
