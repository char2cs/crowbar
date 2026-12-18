use panehost::ExtensionView;
use protocol::{ExtensionId, PaneTypeId, Params};
use store::extensions::ViewTarget;

use crate::panes::surface::kinds::core::core_panes::THREAD_ID;
use crate::panes::surface::kinds::extension::extension_view::route::{Route, of_folder, of_thread};
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(in crate::shell::shell_state::change::placing) fn routed_view(
        &self,
        view: (PaneTypeId, Params),
    ) -> Option<(PaneTypeId, Params)> {
        let thread = view.1.get(THREAD_ID).filter(|_| view.0.is_chat());
        let Some(thread) = thread else {
            return Some(view);
        };
        let target = self.space.thread_view(thread);
        let route = of_thread(target, thread, |found| self.declared_view(found));
        match route.unwrap_or_else(|error| failed(&error, "thread")) {
            Route::View(type_id, params) => Some((type_id, params)),
            Route::Refuse => {
                tracing::info!(thread, "the thread's view is off, so it is not opened");
                None
            },
            Route::Keep => Some(view),
        }
    }

    pub(crate) fn folder_view_pane(
        &self,
        folder: &str,
    ) -> Option<(PaneTypeId, Params)> {
        let target = self.space.folder_view(folder);
        let route = of_folder(target, folder, |found| self.declared_view(found));
        match route.unwrap_or_else(|error| failed(&error, "folder")) {
            Route::View(type_id, params) => Some((type_id, params)),
            Route::Keep | Route::Refuse => {
                tracing::info!(
                    folder,
                    "the folder has no view to enter while its owner is on"
                );
                None
            },
        }
    }

    fn declared_view(
        &self,
        target: &ViewTarget,
    ) -> Option<ExtensionView> {
        let extension = ExtensionId::new(&target.extension).ok()?;
        self.host.extension_view(&extension, &target.view)
    }
}

fn failed(
    error: &crate::error::Error,
    what: &str,
) -> Route {
    tracing::warn!(%error, what, "the view could not be built");
    Route::Keep
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;
    use std::sync::Arc;

    use layout::Tab;
    use panehost::ViewScope;
    use webview::MockPlatform;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::{chat_params, chat_type};
    use crate::system::test_support::{FakeSpace, MemoryFiles, git_tables, local, mock_host_over};

    type Pane = (String, Option<String>, Option<String>);

    fn view(
        id: &str,
        scope: ViewScope,
    ) -> ExtensionView {
        ExtensionView {
            extension: ExtensionId::new("dw").unwrap(),
            id: id.to_owned(),
            entry: format!("ui/index.html#{id}"),
            scope,
        }
    }

    fn on_target(view: &str) -> ViewTarget {
        ViewTarget {
            extension: "dw".into(),
            name: "Deterministic Workflows".into(),
            view: view.into(),
            on: true,
        }
    }

    fn off_target(view: &str) -> ViewTarget {
        ViewTarget {
            on: false,
            ..on_target(view)
        }
    }

    fn shell_over(
        shown: Option<(&str, ViewTarget)>,
        declared: Vec<ExtensionView>,
    ) -> ShellState {
        let space = Rc::new(FakeSpace::default());
        if let Some(shown) = shown {
            space.show_view(shown);
        }
        let tables = git_tables();
        tables.views.declare(&local(), declared);
        let mock = Rc::new(MockPlatform::default());
        let files = Arc::new(MemoryFiles::default());
        let host = mock_host_over(&mock, tables);
        ShellState::new(host, files.store(), space).unwrap()
    }

    fn opened(shell: &ShellState) -> Vec<Pane> {
        let layout = shell.layout();
        let panes = layout.tabs().iter().flat_map(Tab::pane_ids);
        let found = panes.filter_map(|pane| layout.pane(&pane));
        let read = |instance: &layout::PaneInstance, key: &str| {
            instance.params.get(key).map(str::to_owned)
        };
        let named = |held: &layout::PaneInstance| {
            let (thread, folder) = (read(held, "threadId"), read(held, "folderId"));
            let content = ExtensionView::content_of(&held.type_id, &held.params);
            let shown = content.unwrap_or_else(|| held.type_id.clone());
            (shown.to_string(), thread, folder)
        };
        found.map(named).collect()
    }

    fn thread_opened(
        shown: Option<ViewTarget>,
        declared: Vec<ExtensionView>,
    ) -> Vec<Pane> {
        let mut shell = shell_over(shown.map(|shown| ("t1", shown)), declared);
        shell.open_view(chat_type().unwrap(), chat_params("t1").unwrap());
        opened(&shell)
    }

    fn folder_entered(shown: Option<ViewTarget>) -> Vec<Pane> {
        let declared = vec![view("board", ViewScope::Folder)];
        let mut shell = shell_over(shown.map(|shown| ("f1", shown)), declared);
        let entered = shell.folder_view_pane("f1");
        if let Some((type_id, params)) = entered {
            shell.open_view(type_id, params);
        }
        opened(&shell)
    }

    #[test]
    fn a_thread_opens_its_owners_view_in_place_of_chat_and_waits_while_the_owner_is_off() {
        let declared = || vec![view("run", ViewScope::Thread)];
        let chat = ("core.chat".to_owned(), Some("t1".to_owned()), None);
        let run = ("ext.dw.run".to_owned(), Some("t1".to_owned()), None);
        let cases = [
            ("no owner", None, declared(), vec![chat.clone()]),
            (
                "an owner's view",
                Some(on_target("run")),
                declared(),
                vec![run],
            ),
            (
                "a view not yet offered",
                Some(on_target("run")),
                Vec::new(),
                vec![chat],
            ),
            (
                "an owner that is off",
                Some(off_target("board")),
                declared(),
                Vec::new(),
            ),
        ];
        for (name, shown, declared, expected) in cases {
            assert_eq!(thread_opened(shown, declared), expected, "{name}");
        }
    }

    #[test]
    fn entering_a_folder_opens_its_view_with_the_folders_id_only_while_its_owner_is_on() {
        let board = ("ext.dw.board".to_owned(), None, Some("f1".to_owned()));
        let cases = [
            ("owner on", Some(on_target("board")), vec![board]),
            ("owner off", Some(off_target("board")), Vec::new()),
            ("no view", None, Vec::new()),
        ];
        for (name, shown, expected) in cases {
            assert_eq!(folder_entered(shown), expected, "{name}");
        }
    }
}
