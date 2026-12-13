mod cover;
mod field;
mod file_entry;
mod focus_entry;
mod modal;
mod pane_entry;
mod row_activity;
mod row_state;
mod screen;
mod setting_row;
mod settings_entry;
mod sidebar_entry;
mod sources;
mod space_entry;
mod tab_entry;
mod toast_entry;
mod tree_entry;
mod window_entry;

use gpui::{App, Bounds, Pixels};
use serde::Serialize;
use sidebar::FilesSource as _;
use ui::{Appearance, Theme};

use crate::automation::outcome::Outcome;
use crate::automation::snapshot::file_entry::FileEntry;
use crate::automation::snapshot::focus_entry::FocusEntry;
use crate::automation::snapshot::pane_entry::PaneEntry;
use crate::automation::snapshot::screen::Screen;
use crate::automation::snapshot::settings_entry::SettingsEntry;
use crate::automation::snapshot::sidebar_entry::SidebarEntry;
use crate::automation::snapshot::space_entry::SpaceEntry;
use crate::automation::snapshot::tab_entry::TabEntry;
use crate::automation::snapshot::toast_entry::ToastEntry;
use crate::automation::snapshot::tree_entry::TreeEntry;
use crate::automation::snapshot::window_entry::WindowEntry;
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
    panes: Vec<PaneEntry>,
    files: Vec<FileEntry>,
    sidebar: SidebarEntry,
    targets: Vec<String>,
    theme: &'static str,
    toasts: Vec<ToastEntry>,
    modal: Option<Modal>,
    settings: Option<SettingsEntry>,
    focus: FocusEntry,
    window: WindowEntry,
}

pub(crate) fn of_window(
    window: gpui::AnyWindowHandle,
    cx: &mut App,
) -> Outcome {
    let taken = window.update(cx, |root, window, cx| {
        let targets = ui::ClickTargets::listed(window, cx);
        of_root(&root, (window.bounds(), targets), cx)
    });
    taken.unwrap_or_else(Outcome::failed)
}

fn of_root(
    root: &gpui::AnyView,
    (bounds, targets): (Bounds<Pixels>, Vec<String>),
    cx: &App,
) -> Outcome {
    let Ok(shell) = root.clone().downcast::<ShellView>() else {
        return Outcome::failed(NOT_THE_SHELL);
    };
    let sources = shell.read(cx).automation_sources(cx);
    Outcome::Snapshot(Box::new(take(sources, (bounds, targets), cx)))
}

fn take(
    sources: Sources<'_>,
    (bounds, targets): (Bounds<Pixels>, Vec<String>),
    cx: &App,
) -> Snapshot {
    let view = sources.data.view();
    let space = sources.state.space();
    let layout = sources.state.layout();
    let preferences = sources.sidebar.read(cx).preferences();
    let folds = preferences.tree();
    let chat = focused_chat(layout, &space);
    Snapshot {
        screen: Screen::of(sources.cover, sources.data.projects_load()),
        spaces: SpaceEntry::listed(&view),
        tree: TreeEntry::listed(&view, (&folds, chat.as_deref())),
        tabs: TabEntry::listed(layout, &space),
        panes: PaneEntry::listed(layout, (&space, &sources.state.titles())),
        files: FileEntry::listed(&preferences.mode, || view.files()),
        sidebar: SidebarEntry::of(preferences.visibility),
        targets,
        theme: appearance_name(Theme::of(cx).appearance()),
        toasts: ToastEntry::listed(sources.notices.read(cx).shown()),
        modal: sources.modal,
        settings: sources.settings.map(SettingsEntry::of),
        focus: FocusEntry::of(layout, (&space, preferences.mode)),
        window: WindowEntry::of(bounds),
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
