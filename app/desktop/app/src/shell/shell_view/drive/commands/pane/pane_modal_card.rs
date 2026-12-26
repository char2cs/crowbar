use gpui::{AppContext as _, Context, Window};
use panehost::HostEvent;
use protocol::{PaneId, ShellFrame};

use crate::shell::dialogs::modal::pane_modal::PaneModal;
use crate::shell::dialogs::modal::pane_modal_event::PaneModalEvent;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn show_pane_modal(
        &mut self,
        modal: PaneModal,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        if self.modal_open(cx) {
            return false;
        }
        let modal = modal.returning_to(window.focused(cx).as_ref());
        let modal = cx.new(|_| modal);
        let heard = cx.subscribe_in(
            &modal,
            window,
            |this, _, event: &PaneModalEvent, window, cx| match event {
                PaneModalEvent::AskDismiss => this.ask_pane_modal_page(cx),
                PaneModalEvent::Close => this.dismiss_pane_modal(window, cx),
                PaneModalEvent::OpenApproval => {
                    this.dismiss_pane_modal(window, cx);
                    this.show_settings(window, cx);
                },
            },
        );
        self.pane_modal = Some((modal, heard));
        window.focus(&self.focus, cx);
        self.refresh(cx);
        true
    }

    fn ask_pane_modal_page(
        &self,
        cx: &Context<'_, Self>,
    ) {
        let Some(pane) = self.pane_modal_pane(cx) else {
            return;
        };
        if let Err(error) = self
            .state
            .host()
            .send(pane, &ShellFrame::ModalDismissRequest)
        {
            tracing::warn!(%error, "the modal page could not be asked to close");
        }
    }

    pub(crate) fn serve_pane_modal(
        &mut self,
        events: Vec<HostEvent>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        for event in events {
            self.serve_pane_modal_event(event, window, cx);
        }
    }

    fn serve_pane_modal_event(
        &mut self,
        event: HostEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = &self.pane_modal else {
            return;
        };
        let modal = modal.clone();
        match event {
            HostEvent::ModalClosed { pane, result } => {
                self.close_pane_modal((&pane, result), window, cx);
            },
            HostEvent::ModalDismissAnswered { pane, close: true }
                if &pane == modal.read(cx).pane() =>
            {
                self.dismiss_pane_modal(window, cx);
            },
            HostEvent::ModalBusy { pane, busy: true } if &pane == modal.read(cx).pane() => {
                modal.update(cx, PaneModal::work_started);
            },
            HostEvent::ModalBusy { pane, busy: false } if &pane == modal.read(cx).pane() => {
                modal.update(cx, PaneModal::work_finished);
            },
            HostEvent::ModalNeedsApproval { pane } if &pane == modal.read(cx).pane() => {
                modal.update(cx, PaneModal::needs_approval);
            },
            HostEvent::ModalHandlesDismiss { pane } if &pane == modal.read(cx).pane() => {
                modal.update(cx, |modal, _| modal.page_handles_dismiss());
            },
            _ => {},
        }
    }

    pub(crate) fn pane_modal_pane<'a>(
        &self,
        cx: &'a gpui::App,
    ) -> Option<&'a PaneId> {
        let (modal, _) = self.pane_modal.as_ref()?;
        Some(modal.read(cx).pane())
    }

    pub(crate) fn dismiss_pane_modal(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = self.pane_modal.take() else {
            return;
        };
        let cancelled = modal.update(cx, |modal, _| modal.take_run());
        self.cancel_modal_run(cancelled, cx);
        let back = modal.read(cx).back().unwrap_or_else(|| self.focus.clone());
        window.focus(&back, cx);
        if modal.read(cx).hosts_a_page() {
            self.state.forget_page(modal.read(cx).pane());
        }
        self.state.give_keyboard_to_pane();
        self.refresh(cx);
    }

    pub(crate) fn escape_pane_modal(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let Some((modal, _)) = &self.pane_modal else {
            return false;
        };
        modal.update(cx, PaneModal::escape);
        true
    }

    pub(crate) fn fit_modals(
        &mut self,
        wanted: &[(PaneId, u32)],
        cx: &mut Context<'_, Self>,
    ) {
        self.fit_new_thread(wanted, cx);
        self.fit_pane_modal(wanted, cx);
    }

    fn fit_pane_modal(
        &mut self,
        wanted: &[(PaneId, u32)],
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = &self.pane_modal else {
            return;
        };
        let own = modal.read(cx).pane();
        let Some((_, height)) = wanted.iter().rfind(|(pane, _)| pane == own) else {
            return;
        };
        if modal.update(cx, |modal, cx| modal.fit(*height, cx)) {
            self.refresh(cx);
        }
    }

    pub(crate) fn follow_pane_modal_title(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((modal, _)) = &self.pane_modal else {
            return;
        };
        let pane = modal.read(cx).pane().clone();
        let Some(title) = self.state.titles().get(&pane) else {
            return;
        };
        modal.update(cx, |modal, cx| modal.set_title(title.as_str(), cx));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::{CommandId, PaneFrame};
    use webview::{Call, Visibility};

    use super::*;
    use crate::shell::dialogs::modal::modal_attribution::ModalAttribution;
    use crate::shell::dialogs::modal::modal_size::ModalSize;
    use crate::shell::shell_view::drive::commands::pane::split_behind_modal::SplitBehindModal;
    use crate::shell::shell_view::test_support::{
        Opened, PLACED, listed, pictured, register, tell_shell, view_of, visibility_of,
    };
    use crate::system::test_support::open_chat_beside;

    fn panes(opened: &Opened) -> Vec<PaneId> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let showing = shell.state.showing();
            showing.map_or_default(layout::Tab::pane_ids)
        })
    }

    fn modal_over_a_split(cx: &mut TestAppContext) -> SplitBehindModal {
        let mut opened = listed(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            open_chat_beside(&mut shell.state, "t2");
            shell.pane_area.placement = Some((webview::ParentWindow::X11(9), PLACED));
            shell.refresh(cx);
        });
        let (behind, page) = {
            let ids = panes(&opened);
            (ids[0].clone(), ids[1].clone())
        };
        register(&mut opened, &behind);
        register(&mut opened, &page);
        let attribution = ModalAttribution {
            extension: "Git".into(),
            host: None,
        };
        let held = PaneModal::new(page.clone(), attribution, "Discard", ModalSize::Small);
        let shell = opened.shell.clone();
        let shown = shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.show_pane_modal(held, window, cx)
        });
        assert!(shown, "opened");
        opened.window.run_until_parked();
        SplitBehindModal {
            opened,
            behind,
            page,
        }
    }

    fn visibility(
        opened: &mut Opened,
        pane: &PaneId,
    ) -> Option<Visibility> {
        let view = view_of(opened, pane);
        let calls = opened.mock.calls();
        let mut latest_first = calls.iter().rev();
        latest_first.find_map(|call| visibility_of(call, view))
    }

    fn open_pane(opened: &Opened) -> Option<PaneId> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.pane_modal_pane(cx).cloned()
        })
    }

    fn dismiss() -> PaneFrame {
        PaneFrame::RunCommand {
            command: CommandId::new("newThread.dismiss").unwrap(),
        }
    }

    #[gpui::test]
    fn the_modal_s_page_stays_shown_while_every_other_pane_is_covered(cx: &mut TestAppContext) {
        let SplitBehindModal {
            mut opened,
            behind,
            page,
        } = modal_over_a_split(cx);
        pictured(&mut opened);
        assert_eq!(visibility(&mut opened, &behind), Some(Visibility::Covered));
        assert_eq!(visibility(&mut opened, &page), Some(Visibility::Shown));
        let placed = opened
            .mock
            .calls()
            .into_iter()
            .rev()
            .find_map(|call| match call {
                Call::Place { id, placement } if id == view_of(&mut opened, &page) => {
                    Some(placement.clip)
                },
                _ => None,
            });
        assert!(placed.is_some(), "the page is placed in the card");
    }

    #[gpui::test]
    fn only_one_modal_opens_per_window(cx: &mut TestAppContext) {
        let SplitBehindModal {
            mut opened, page, ..
        } = modal_over_a_split(cx);
        let attribution = ModalAttribution {
            extension: "Other".into(),
            host: None,
        };
        let second = PaneModal::new(page.clone(), attribution, "Again", ModalSize::Small);
        let shell = opened.shell.clone();
        let shown = shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.show_pane_modal(second, window, cx)
        });
        assert!(!shown, "refused while one is up");
        assert_eq!(open_pane(&opened), Some(page));
    }

    #[gpui::test]
    fn a_dismiss_is_honoured_only_from_the_modal_s_own_pane(cx: &mut TestAppContext) {
        let SplitBehindModal {
            mut opened,
            behind,
            page,
        } = modal_over_a_split(cx);
        tell_shell(&mut opened, (&behind, dismiss()));
        assert_eq!(open_pane(&opened), Some(page.clone()), "not its own");
        tell_shell(&mut opened, (&page, dismiss()));
        assert_eq!(open_pane(&opened), None);
    }

    #[gpui::test]
    fn escape_closes_a_modal_whose_page_never_asked(cx: &mut TestAppContext) {
        let SplitBehindModal { mut opened, .. } = modal_over_a_split(cx);
        opened.window.simulate_keystrokes("escape");
        assert_eq!(open_pane(&opened), None);
    }

    #[gpui::test]
    fn closing_returns_the_keys_to_where_they_were_and_the_page_title_follows_the_page(
        cx: &mut TestAppContext
    ) {
        let SplitBehindModal {
            mut opened,
            behind,
            page,
        } = modal_over_a_split(cx);
        tell_shell(
            &mut opened,
            (
                &page,
                PaneFrame::SetTitle {
                    title: "Delete repository".parse().unwrap(),
                },
            ),
        );
        let title = opened.shell.read_with(&opened.window, |shell, cx| {
            let (modal, _) = shell.pane_modal.as_ref()?;
            Some(modal.read(cx).heading_text())
        });
        assert_eq!(title.as_deref(), Some("Delete repository"));
        tell_shell(&mut opened, (&page, dismiss()));
        pictured(&mut opened);
        assert_eq!(visibility(&mut opened, &behind), Some(Visibility::Shown));
    }

    fn asked_to_dismiss(opened: &Opened) -> usize {
        opened
            .mock
            .calls()
            .iter()
            .filter(|call| matches!(call, Call::Eval { script, .. } if script.contains("modal.dismissRequest")))
            .count()
    }

    #[gpui::test]
    fn a_page_closes_only_its_own_modal(cx: &mut TestAppContext) {
        let SplitBehindModal {
            mut opened,
            behind,
            page,
        } = modal_over_a_split(cx);
        tell_shell(
            &mut opened,
            (&behind, PaneFrame::ModalClose { result: None }),
        );
        assert_eq!(open_pane(&opened), Some(page.clone()), "not its own");
        tell_shell(&mut opened, (&page, PaneFrame::ModalClose { result: None }));
        assert_eq!(open_pane(&opened), None);
    }

    #[gpui::test]
    fn a_page_that_handles_dismissal_is_asked_and_decides(cx: &mut TestAppContext) {
        let SplitBehindModal {
            mut opened, page, ..
        } = modal_over_a_split(cx);
        tell_shell(&mut opened, (&page, PaneFrame::ModalHandlesDismiss));
        opened.window.simulate_keystrokes("escape");
        assert_eq!(asked_to_dismiss(&opened), 1, "asked");
        assert_eq!(open_pane(&opened), Some(page.clone()), "still open");
        tell_shell(
            &mut opened,
            (&page, PaneFrame::ModalDismissAnswer { close: false }),
        );
        assert_eq!(open_pane(&opened), Some(page.clone()), "kept open");
        tell_shell(
            &mut opened,
            (&page, PaneFrame::ModalDismissAnswer { close: true }),
        );
        assert_eq!(open_pane(&opened), None);
    }
}
