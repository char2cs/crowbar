use gpui::Context;
use layout::Command;
use panehost::PaneSpec;
use protocol::PaneId;
use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::workspace::Workspace;

const LIMIT: &str = "open-limit";
const REMEMBERED: usize = 10;

impl Workspace {
    pub(super) fn remember_closed(
        &mut self,
        command: &Command,
    ) {
        let layout = self.layout.layout();
        let closed = layout.closed_by(command);
        let specs = closed.iter().filter_map(|pane| layout.pane(pane));
        self.closed.extend(specs.filter_map(PaneSpec::reopened));
        let excess = self.closed.len().saturating_sub(REMEMBERED);
        self.closed.drain(..excess);
    }

    pub(super) fn tell_full(
        &self,
        panes: &[PaneId],
        cx: &mut Context<'_, Self>,
    ) {
        let names: Vec<_> = panes.iter().filter_map(|pane| self.name_of(pane)).collect();
        if let Some(text) = ideshell::closed_for_room(&names) {
            let said = ToastContent::new(ToastKind::Info, text);
            self.show_toast(LIMIT, said, cx);
        }
    }

    pub(crate) fn show_toast(
        &self,
        key: &str,
        said: ToastContent,
        cx: &mut Context<'_, Self>,
    ) {
        let toast = (said, ToastLifetime::Auto);
        self.toasts.update(cx, |toasts, cx| {
            toasts.show(key.to_owned(), toast, cx);
        });
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;
    use crate::workspace::part::choices::Choices;

    #[gpui::test]
    fn the_oldest_tab_leaves_when_the_limit_is_reached(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.choose(Choices {
            open_limit: 2,
            ..Choices::default()
        });
        for name in ["a.rs", "b.rs", "c.rs"] {
            screen.open_file(name);
        }
        assert_eq!(screen.tabs(), ["b.rs", "c.rs"]);
        let said = "Closed a.rs to stay within the open tab limit.";
        assert_eq!(screen.toasts(), [said]);
    }
}
