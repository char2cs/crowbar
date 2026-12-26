mod outline;
mod overlay;
mod settings;
mod sources;
mod workspace;

use gpui::{App, Bounds, Pixels};
use serde::Serialize;
use sidebar::FilesSource as _;
use ui::{Appearance, Theme};

use crate::panes::strip::tracking::focus::focused_chat::focused_chat;
use crate::shell::shell_view::ShellView;
use crate::system::automation::report::snapshot::outline::file_entry::FileEntry;
use crate::system::automation::report::snapshot::outline::sidebar_entry::SidebarEntry;
use crate::system::automation::report::snapshot::outline::space_entry::SpaceEntry;
use crate::system::automation::report::snapshot::outline::tree_entry::TreeEntry;
use crate::system::automation::report::snapshot::overlay::backend::Backend;
use crate::system::automation::report::snapshot::overlay::screen::Screen;
use crate::system::automation::report::snapshot::overlay::toast_entry::ToastEntry;
use crate::system::automation::report::snapshot::settings::settings_entry::SettingsEntry;
use crate::system::automation::report::snapshot::workspace::focus_entry::FocusEntry;
use crate::system::automation::report::snapshot::workspace::host_entry::HostEntry;
use crate::system::automation::report::snapshot::workspace::pane_entry::PaneEntry;
use crate::system::automation::report::snapshot::workspace::tab_entry::TabEntry;
use crate::system::automation::report::snapshot::workspace::window_entry::WindowEntry;
pub(crate) use overlay::cover::Cover;
pub(crate) use overlay::modal::Modal;
pub(crate) use sources::Sources;

const THEME: &str = "theme";
const NOT_THE_SHELL: &str = "the driven window is not the shell";

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct Snapshot {
    screen: Screen,
    backend: Backend,
    hosts: Vec<HostEntry>,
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
    popover: Option<&'static str>,
    settings: Option<SettingsEntry>,
    focus: FocusEntry,
    window: WindowEntry,
}

impl Snapshot {
    pub(crate) fn offer(
        &mut self,
        targets: impl Iterator<Item = String>,
    ) {
        self.targets.extend(targets);
    }
}

pub(crate) fn of_window(
    window: gpui::AnyWindowHandle,
    cx: &mut App,
) -> anyhow::Result<Snapshot> {
    window.update(cx, |root, window, cx| {
        let targets = ui::ClickTargets::listed(window, cx);
        of_root(&root, (window.bounds(), targets), cx)
    })?
}

fn of_root(
    root: &gpui::AnyView,
    (bounds, targets): (Bounds<Pixels>, Vec<String>),
    cx: &App,
) -> anyhow::Result<Snapshot> {
    let Ok(shell) = root.clone().downcast::<ShellView>() else {
        anyhow::bail!(NOT_THE_SHELL);
    };
    let shell = shell.read(cx);
    let sources = shell.automation_sources(cx);
    let active = sources.data.active_project();
    let popover = shell.popover_picker(active.as_deref()).map(|_| THEME);
    Ok(Snapshot {
        popover,
        ..take(sources, (bounds, targets), cx)
    })
}

fn take(
    sources: Sources<'_>,
    (bounds, targets): (Bounds<Pixels>, Vec<String>),
    cx: &App,
) -> Snapshot {
    let view = sources.data.view(store::Follower::MAIN);
    let space = sources.state.space();
    let layout = sources.state.layout();
    let preferences = sources.sidebar.read(cx).preferences();
    let folds = preferences.tree();
    let chat = focused_chat(layout, &space);
    Snapshot {
        screen: Screen::of(sources.cover, sources.data.projects_load()),
        backend: Backend::of(sources.connection),
        hosts: HostEntry::listed(&view),
        spaces: SpaceEntry::listed(&view),
        tree: TreeEntry::listed(&view, (&folds, chat.as_deref())),
        tabs: TabEntry::listed(layout, (&space, &|id| sources.tabs.read(cx).label_of(id))),
        panes: PaneEntry::listed(layout, (&space, &sources.state.titles())),
        files: FileEntry::listed(&preferences.mode, || view.files()),
        sidebar: SidebarEntry::of(preferences.visibility),
        targets,
        theme: appearance_name(Theme::app(cx).appearance()),
        toasts: ToastEntry::listed(sources.notices.read(cx).shown()),
        modal: sources.modal,
        popover: None,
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
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_view::test_support::listed;

    #[test]
    fn appearances_are_named_light_and_dark() {
        assert_eq!(appearance_name(Appearance::Light), "light");
        assert_eq!(appearance_name(Appearance::Dark), "dark");
    }

    #[gpui::test]
    fn the_open_theme_popover_is_reported_until_it_closes(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        for expected in [Some("theme"), None] {
            opened
                .shell
                .update_in(&mut opened.window, ShellView::toggle_theme_popover);
            opened.window.run_until_parked();
            let taken = cx.update(|cx| of_window(window, cx)).unwrap();
            assert_eq!(taken.popover, expected);
        }
    }
}
