use gpui::{Context, Window};
use protocol::{ModalResult, PaneId};
use sidebar::{Command, Sink as _};

use crate::shell::dialogs::modal::modal_runner::{Closing, ModalRun};
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::commands::global::modal_commands::NOT_RUN;

impl ShellView {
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
            post @ Closing::Post { .. } => self.post_close(post, window, cx),
        }
    }

    fn post_close(
        &mut self,
        post: Closing,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Closing::Post {
            command,
            space,
            then,
        } = post
        else {
            return;
        };
        let Command::CloseModal(close) = &command else {
            return;
        };
        let (row, extension) = (close.row.clone(), close.extension.clone());
        let asked = (extension.as_str(), space.as_deref());
        if !close.holds {
            self.post_row_item(&command, cx);
            return self.run_modal_then(asked, then, (window, cx));
        }
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.hide_held(&row, cx));
        if let Err(error) = self.data.commands(store::Follower::MAIN).dispatch(command) {
            return self.post_refused(&row, error.to_string(), cx);
        }
        self.run_modal_then(asked, then, (window, cx));
    }

    fn post_refused(
        &mut self,
        row: &sidebar::RowId,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.removal_refused(row, reason, cx));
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
            .commands(store::Follower::MAIN)
            .modal_gone((&run.host_id, &run.extension));
        let Some(reason) = gone else {
            return;
        };
        self.dismiss_pane_modal(window, cx);
        if !run.holds {
            return self.show_refusal(NOT_RUN.to_owned(), reason, cx);
        }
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
    use protocol::{ModalConsent, ModalResult, PaneId};

    use crate::shell::dialogs::modal::modal_runner::test_support::opening;
    use crate::shell::shell_view::drive::commands::global::modal_commands::tests::{
        click_item, clicked, held_run, open, open_pane, page, page_says, posted_after, records,
        seeded,
    };
    use crate::shell::shell_view::test_support::{Opened, listed};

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
    fn a_dialog_of_an_item_that_takes_nothing_away_leaves_its_row_and_posts_once(
        cx: &mut TestAppContext
    ) {
        let values = serde_json::json!({"name": "feat"});
        let (mut opened, daemon) = clicked(cx, "git.move");
        assert_eq!(held_run(&opened), None, "the row stays");
        assert!(open_pane(&opened).is_some(), "the dialog is open");
        let result = ModalResult {
            value: Some(values.clone()),
            ..ModalResult::default()
        };
        let pane = open_pane(&opened).unwrap();
        page_says(&mut opened, (&pane, Some(result)));
        let posted = posted_after(&mut opened, &daemon, std::time::Duration::ZERO);
        assert_eq!(posted.len(), 1, "{posted:?}");
        assert_eq!(posted[0]["id"], "git.move");
        assert_eq!(posted[0]["values"], values);
        assert_eq!(posted[0].get("consent"), None);
        assert_eq!(held_run(&opened), None, "the row still stands");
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
