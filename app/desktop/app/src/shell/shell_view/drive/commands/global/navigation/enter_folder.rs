use gpui::Context;

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn enter_folder(
        &mut self,
        folder: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(view) = self.state.folder_view_pane(folder) else {
            return;
        };
        self.open_from_sidebar(view, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use store::extensions::ViewTarget;

    use crate::shell::shell_view::test_support::{Opened, open_shell, panes_of};
    use crate::system::test_support::DW_BOARD;

    fn on_target() -> ViewTarget {
        ViewTarget {
            extension: "dw".into(),
            name: "Deterministic Workflows".into(),
            view: "board".into(),
            on: true,
        }
    }

    fn off_target() -> ViewTarget {
        ViewTarget {
            on: false,
            ..on_target()
        }
    }

    fn entering(
        opened: &mut Opened,
        folder: &str,
    ) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.enter_folder(folder, cx);
        });
        opened.window.run_until_parked();
    }

    fn boards(opened: &Opened) -> usize {
        let shell = opened.shell.clone();
        shell.read_with(&opened.window, |shell, _| panes_of(shell, DW_BOARD).len())
    }

    #[gpui::test]
    fn entering_a_folder_opens_its_view_once_in_the_pane_tab(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened.space.show_view(("f1", on_target()));
        entering(&mut opened, "f1");
        entering(&mut opened, "f1");
        assert_eq!(boards(&opened), 1);
    }

    #[gpui::test]
    fn a_folder_whose_owner_is_off_or_that_has_no_view_opens_nothing(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened.space.show_view(("f1", off_target()));
        entering(&mut opened, "f1");
        entering(&mut opened, "f2");
        assert_eq!(boards(&opened), 0);
    }
}
