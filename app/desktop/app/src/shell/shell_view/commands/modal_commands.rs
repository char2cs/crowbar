use gpui::{Context, Window};
use protocol::{ModalResult, PaneId};
use sidebar::{Command, RowId, Sink as _};
use store::extensions::{ModalOpening, RowOpening};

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
        let opening = self.data.commands().row_opening((row, extension, action));
        match opening {
            Err(error) => {
                self.show_refusal(format!("Failed to run {action}"), error.to_string(), cx);
            },
            Ok(RowOpening::Call) => self.post_row_item(command, cx),
            Ok(RowOpening::Modal(opening)) => self.open_declared_modal(row, &opening, (window, cx)),
            Ok(RowOpening::NewThread(draft)) => self.open_new_thread(&draft, window, cx),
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

    pub(crate) fn close_gone_modal(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = &self.pane_modal else {
            return;
        };
        let Some(run) = modal.read(cx).run().cloned() else {
            return;
        };
        let gone = self
            .data
            .commands()
            .modal_gone((&run.host_id, &run.extension));
        let Some(reason) = gone else {
            return;
        };
        self.dismiss_pane_modal(window, cx);
        self.sidebar.update(cx, |sidebar, cx| {
            sidebar.removal_refused(&run.row, reason, cx);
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
    use crate::shell::shell_view::test_support::{Opened, SPACE, listed};

    fn open(
        opened: &mut Opened,
        opening: &ModalOpening,
    ) {
        seeded(opened, &records("enabled", "running"));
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

    const CONTRIBUTIONS: &str = concat!(
        r#"{"extensions":[{"id":"git","name":"Git","modals":["#,
        r#"{"id":"discard","title":"Discard","entry":"ui/discard.html","size":"small","params":["folder"]}],"#,
        r#""actions":["#,
        r#"{"id":"git.discard","surface":"row","placement":"hover","opens":{"modal":"discard","onClose":"git.discard-done"}},"#,
        r#"{"id":"git.import","surface":"row","placement":"hover","opens":{"newThread":{"mode":"import"}}},"#,
        r#"{"id":"git.clone","surface":"row","placement":"hover","opens":{"newThread":{"mode":"clone"}}},"#,
        r#"{"id":"git.plain","surface":"row","placement":"hover"}"#,
        r#"]}]}"#,
    );

    fn records(
        desired: &str,
        state: &str,
    ) -> String {
        format!(
            r#"{{"extensions":[{{"id":"git","desired":"{desired}","state":"{state}"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        )
    }

    fn seeded(
        opened: &mut Opened,
        records: &str,
    ) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell
                .data
                .list_extension_folder((SPACE, "f"), (CONTRIBUTIONS, records));
        });
    }

    fn click_item(
        opened: &mut Opened,
        action: &str,
    ) {
        let command = Command::RunRowAction {
            row: RowId::from("f"),
            extension: "git".into(),
            action: action.into(),
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.run_row_item(&command, (window, cx));
        });
        opened.window.run_until_parked();
    }

    fn data_changed(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_changed(cx);
            shell.close_gone_modal(window, cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_click_on_a_declared_item_opens_its_modal_and_a_result_or_escape_closes_it(
        cx: &mut TestAppContext
    ) {
        let result = Some(ModalResult {
            consent: Some(ModalConsent::DiscardWorkAtRisk),
            ..ModalResult::default()
        });
        for closing in [result, None] {
            let mut opened = listed(cx);
            seeded(&mut opened, &records("enabled", "running"));
            click_item(&mut opened, "git.discard");
            assert_eq!(open_pane(&opened), Some(page()), "{closing:?}");
            page_says(&mut opened, (&page(), closing));
            assert_eq!(open_pane(&opened), None);
        }
    }

    #[gpui::test]
    fn an_item_that_declares_no_modal_and_a_refused_new_thread_open_none(cx: &mut TestAppContext) {
        for action in ["git.plain", "git.clone", "git.unknown"] {
            let mut opened = listed(cx);
            seeded(&mut opened, &records("enabled", "running"));
            click_item(&mut opened, action);
            assert_eq!(open_pane(&opened), None, "{action}");
        }
    }

    #[gpui::test]
    fn a_modal_closes_when_its_extension_stops_crashes_or_is_uninstalled(cx: &mut TestAppContext) {
        let stopped = records("disabled", "off");
        let crashed = records("enabled", "crashed");
        let uninstalled = r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#.to_owned();
        for (name, after) in [
            ("off", stopped),
            ("crashed", crashed),
            ("uninstalled", uninstalled),
        ] {
            let mut opened = listed(cx);
            seeded(&mut opened, &records("enabled", "running"));
            click_item(&mut opened, "git.discard");
            data_changed(&mut opened);
            assert_eq!(open_pane(&opened), Some(page()), "{name}: still running");
            seeded(&mut opened, &after);
            data_changed(&mut opened);
            assert_eq!(open_pane(&opened), None, "{name}");
        }
    }
}
