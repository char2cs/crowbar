use gpui::{Context, Window};
use protocol::{ModalResult, PaneId};
use sidebar::{Command, RowId, Sink as _};
use store::extensions::ModalOpening;

use crate::shell::dialogs::modal_runner::{Closing, ModalRun, Waiting, attribution_of, page_of};
use crate::shell::dialogs::modal_size::ModalSize;
use crate::shell::dialogs::pane_modal::PaneModal;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn run_row_item(
        &mut self,
        command: &Command,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        let Command::RunRowAction {
            row,
            extension,
            action,
        } = command
        else {
            return;
        };
        let opening = self.data.commands().modal_opening((row, extension, action));
        match opening {
            Err(reason) => self.show_refusal(format!("Failed to run {action}"), reason, cx),
            Ok(None) => self.post_row_item(command, cx),
            Ok(Some(opening)) => self.open_declared_modal(row, &opening, (window, cx)),
        }
    }

    fn post_row_item(
        &mut self,
        command: &Command,
        cx: &mut Context<'_, Self>,
    ) {
        if let Err(error) = self.data.commands().dispatch(command.clone()) {
            self.show_refusal("Failed to run the item".to_owned(), error.to_string(), cx);
        }
    }

    fn open_declared_modal(
        &mut self,
        row: &RowId,
        opening: &ModalOpening,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        if opening.when.is_none() {
            self.show_modal_run(row, opening, (window, cx));
            return;
        }
        let held = Command::RunHeldRowAction {
            row: row.clone(),
            extension: opening.extension.clone(),
            action: opening.action.clone(),
        };
        self.modal_runner.wait(Waiting {
            row: row.clone(),
            opening: opening.clone(),
        });
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.hold_then(row, &held, cx));
    }

    pub(crate) fn removal_refused(
        &mut self,
        row: &RowId,
        reason: String,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        let opens = self
            .modal_runner
            .take(row)
            .filter(|waiting| waiting.refused_for_its_reason(&reason));
        match opens {
            Some(waiting) => self.show_modal_run(row, &waiting.opening, (window, cx)),
            None => self
                .sidebar
                .update(cx, |sidebar, cx| sidebar.removal_refused(row, reason, cx)),
        }
    }

    fn show_modal_run(
        &mut self,
        row: &RowId,
        opening: &ModalOpening,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.hold_for_modal(row, cx));
        let page = page_of(opening);
        let Ok(pane) = page.pane_id() else {
            self.restore_held_row(row, cx);
            return;
        };
        let size = ModalSize::from_decl(&opening.modal.size);
        let modal = PaneModal::new(pane, attribution_of(opening), &opening.modal.title, size)
            .hosting(page)
            .running(ModalRun::of(row, opening));
        if !self.show_pane_modal(modal, window, cx) {
            self.restore_held_row(row, cx);
        }
    }

    fn restore_held_row(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.restore_held(row, cx));
    }

    pub(crate) fn close_pane_modal(
        &mut self,
        (pane, result): (&PaneId, Option<ModalResult>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = &self.pane_modal else {
            return;
        };
        let modal = modal.clone();
        if modal.read(cx).pane() != pane {
            return;
        }
        let run = modal.update(cx, |modal, _| modal.take_run());
        self.dismiss_pane_modal(window, cx);
        let Some(run) = run else {
            return;
        };
        match run.closing(result, daemonapi::Uuid::random().to_string()) {
            Closing::Restore(row) => self.restore_held_row(&row, cx),
            Closing::Post(command) => self.post_close(command, cx),
        }
    }

    fn post_close(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) {
        let Command::CloseModal(close) = &command else {
            return;
        };
        let row = close.row.clone();
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.hide_held(&row, cx));
        let Err(error) = self.data.commands().dispatch(command) else {
            return;
        };
        self.sidebar.update(cx, |sidebar, cx| {
            sidebar.removal_refused(&row, error.to_string(), cx);
        });
    }

    pub(crate) fn cancel_modal_run(
        &mut self,
        run: Option<ModalRun>,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(run) = run {
            self.restore_held_row(&run.row, cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use panehost::HostEvent;
    use protocol::{ModalConsent, ModalResult, PaneId};
    use store::extensions::ModalOpening;

    use super::*;
    use crate::shell::dialogs::modal_runner::test_support::opening;
    use crate::shell::shell_view::test_support::{Opened, listed};

    fn open(
        opened: &mut Opened,
        opening: &ModalOpening,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.show_modal_run(&RowId::from("f"), opening, (window, cx));
        });
        opened.window.run_until_parked();
    }

    fn open_pane(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.pane_modal_pane(cx).cloned()
        })
    }

    fn page() -> PaneId {
        PaneId::new("modal:git.discard").unwrap()
    }

    fn page_says(
        opened: &mut Opened,
        (pane, result): (&PaneId, Option<ModalResult>),
    ) {
        let event = HostEvent::ModalClosed {
            pane: pane.clone(),
            result,
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.serve_pane_modal(vec![event], window, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_declared_modal_opens_its_page_in_the_native_card(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        open(&mut opened, &opening(None, None));
        assert_eq!(open_pane(&opened), Some(page()));
        open(&mut opened, &opening(None, None));
        assert_eq!(open_pane(&opened), Some(page()), "one modal per window");
    }

    #[gpui::test]
    fn a_cancel_and_a_result_close_the_modal_only_for_its_own_page(cx: &mut TestAppContext) {
        let cases = [
            (None, Some(ModalResult::default())),
            (Some("git.discard-done"), None),
            (
                Some("git.discard-done"),
                Some(ModalResult {
                    consent: Some(ModalConsent::DiscardWorkAtRisk),
                    ..ModalResult::default()
                }),
            ),
        ];
        for (on_close, result) in cases {
            let mut opened = listed(cx);
            open(&mut opened, &opening(on_close, None));
            let stranger = PaneId::new("other").unwrap();
            page_says(&mut opened, (&stranger, result.clone()));
            assert_eq!(open_pane(&opened), Some(page()), "not its own");
            page_says(&mut opened, (&page(), result));
            assert_eq!(open_pane(&opened), None, "{on_close:?}");
        }
    }
}
