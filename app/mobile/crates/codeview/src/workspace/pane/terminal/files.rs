use std::path::PathBuf;

use gpui::Context;
use layout::Command;
use panehost::{FileTarget, PaneSpec, terminal_root};
use protocol::PaneId;
use ui::{ToastContent, ToastKind};

use crate::workspace::Workspace;
use crate::workspace::pane::terminal::requests::TERMINAL;

const DIRECTORY: &str = "directory";
const CANNOT_OPEN: &str = "Cannot open file";

impl Workspace {
    pub(crate) fn open_printed(
        &mut self,
        (pane, printed): (&PaneId, &str),
        line: Option<u32>,
        cx: &mut Context<'_, Self>,
    ) {
        let (Some(owner), Some(thread)) = (self.ids.owner_of(pane), &self.thread) else {
            return;
        };
        let workspace = self.folder.workspace_root().map(PathBuf::from);
        let state = self.layout().pane(pane).map(|held| held.state.as_value());
        let directory = state.and_then(|state| state.get(DIRECTORY)?.as_str());
        let root = terminal_root(directory, workspace.as_deref());
        let Some(absolute) = terminal::resolve_file_path(printed, root.as_deref()) else {
            let text = format!("Could not resolve {printed} to a path.");
            return self.cannot_open(text, cx);
        };
        let on = (workspace.as_deref(), Some(thread.host.as_str()));
        let spec = match FileTarget::of(&absolute, on) {
            FileTarget::Workspace(path) => PaneSpec::editor(owner.chat(), &path),
            FileTarget::Host(path) => PaneSpec::host_file(owner.chat(), &path),
            FileTarget::Outside(path) => {
                let text = format!("{path} is outside the current workspace.");
                return self.cannot_open(text, cx);
            },
        };
        let spec = spec.and_then(|spec| match line {
            Some(line) => spec.at_line(line),
            None => Ok(spec),
        });
        if self.layout().pane(pane).is_some() {
            let pane = pane.clone();
            self.apply(vec![Command::FocusPane { pane }], cx);
        }
        self.open(spec, cx);
        cx.emit(crate::workspace::part::event::Event::Turn(
            stage::Page::Code,
        ));
    }

    fn cannot_open(
        &self,
        text: String,
        cx: &mut Context<'_, Self>,
    ) {
        let said = ToastContent::new(ToastKind::Error, text).titled(CANNOT_OPEN);
        self.show_toast(TERMINAL, said, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_printed_file_opens_when_it_is_in_the_folder(cx: &mut TestAppContext) {
        let cases = [
            ("src/a.rs", vec!["Terminal 1", "a.rs"], 0),
            ("/work/app/src/a.rs", vec!["Terminal 1", "a.rs"], 0),
            ("/etc/hosts", vec!["Terminal 1"], 1),
        ];
        for (printed, tabs, toasts) in cases {
            let mut screen = Screen::open(cx);
            screen.documents.holding("src/a.rs", "saved");
            screen.press("open terminal");
            screen.file_tapped(printed);
            assert_eq!(screen.tabs(), tabs, "{printed}");
            assert_eq!(screen.toasts().len(), toasts, "{printed}");
        }
    }
}
