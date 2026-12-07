mod cover;
mod field;
mod modal;
mod row_state;
mod screen;
mod sources;
mod space_entry;
mod tab_entry;
mod toast_entry;
mod tree_entry;

use gpui::App;
use serde::Serialize;
use ui::{Appearance, Theme};

use crate::automation::outcome::Outcome;
use crate::automation::snapshot::screen::Screen;
use crate::automation::snapshot::space_entry::SpaceEntry;
use crate::automation::snapshot::tab_entry::TabEntry;
use crate::automation::snapshot::toast_entry::ToastEntry;
use crate::automation::snapshot::tree_entry::TreeEntry;
use crate::panes::tracking::focused_chat::focused_chat;
use crate::shell::shell_view::ShellView;
pub(crate) use cover::Cover;
pub(crate) use modal::Modal;
pub(crate) use sources::Sources;

const NOT_THE_SHELL: &str = "the driven window is not the shell";

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct Snapshot {
    screen: Screen,
    spaces: Vec<SpaceEntry>,
    tree: Vec<TreeEntry>,
    tabs: Vec<TabEntry>,
    theme: &'static str,
    toasts: Vec<ToastEntry>,
    modal: Option<Modal>,
}

pub(crate) fn of_root(
    root: &gpui::AnyView,
    cx: &App,
) -> Outcome {
    let Ok(shell) = root.clone().downcast::<ShellView>() else {
        return Outcome::failed(NOT_THE_SHELL);
    };
    let sources = shell.read(cx).automation_sources(cx);
    Outcome::Snapshot(Box::new(take(&sources, cx)))
}

fn take(
    sources: &Sources<'_>,
    cx: &App,
) -> Snapshot {
    let view = sources.data.view();
    let space = sources.state.space();
    let layout = sources.state.layout();
    let folds = sources.sidebar.read(cx).preferences().tree();
    let chat = focused_chat(layout, &space);
    Snapshot {
        screen: Screen::of(sources.cover, sources.data.projects_load()),
        spaces: SpaceEntry::listed(&view),
        tree: TreeEntry::listed(&view, (&folds, chat.as_deref())),
        tabs: TabEntry::listed(layout, &space),
        theme: appearance_name(Theme::of(cx).appearance()),
        toasts: ToastEntry::listed(sources.notices.read(cx).shown()),
        modal: sources.modal.clone(),
    }
}

fn appearance_name(appearance: Appearance) -> &'static str {
    match appearance {
        Appearance::Light => "light",
        Appearance::Dark => "dark",
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn appearances_are_named_light_and_dark() {
        assert_eq!(appearance_name(Appearance::Light), "light");
        assert_eq!(appearance_name(Appearance::Dark), "dark");
    }
}
