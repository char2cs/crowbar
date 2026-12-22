use crate::shell::dialogs::modal::modal_runner::ModalRunner;
use crate::shell::dialogs::prompt::unsaved::queue::close_queue::CloseQueue;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::part::built::Built;
use crate::shell::shell_view::compose::assembly::part::children::build_children;
use crate::shell::shell_view::compose::assembly::part::shell_parts::ShellParts;
use crate::shell::shell_view::compose::assembly::part::watches::Watches;
use crate::shell::shell_view::drive::events::notice::first_run::first_run_state::FirstRunState;
use crate::shell::shell_view::drive::events::stream::backend;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_memory::ThemeMemory;
use crate::shell::window::notice::readout::view::readout_state;
use gpui::Context;
use gpui::FocusHandle;
use gpui::Window;
use keymap::Keymap;
use std::sync::Arc;
use store::SettingsAdapter;

impl ShellView {
    pub(crate) fn new(
        parts: ShellParts,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let (requests, queue) = (parts.requests.clone(), parts.queue.clone());
        let mut built = build_children(&parts, &requests, window, cx);
        built.subscriptions = Self::subscribe_children(&built, window, cx);
        let resync = cx.observe_in(&built.pane_area.cover, window, |this, _, window, cx| {
            this.close_theme_popover_under_a_modal(window, cx);
            this.check_swipe(cx);
            this.sync(cx);
        });
        built.subscriptions.push(resync);
        let regate = cx.observe(&built.startup, Self::follow_gate);
        built.subscriptions.push(regate);
        let mut view = Self::assemble(parts, built, requests, cx.focus_handle());
        view.begin(queue, window, cx);
        view
    }

    fn assemble(
        parts: ShellParts,
        built: Built,
        requests: async_channel::Sender<ShellRequest>,
        focus: FocusHandle,
    ) -> Self {
        Self {
            state: parts.state,
            link: parts.link,
            preferences_path: parts.preferences_path,
            sidebar: built.sidebar,
            tabs: built.tabs,
            tab_inputs: None,
            layout: built.layout,
            backdrop: built.backdrop,
            source: built.source,
            startup: built.startup,
            remote_folders: None,
            folder_import: None,
            file_prompt: None,
            name_prompt: None,
            new_thread: None,
            pane_modal: None,
            modal_runner: ModalRunner::default(),
            pairing: None,
            device_offer: None,
            first_run: FirstRunState::default(),
            closes: CloseQueue::default(),
            theme_popover: None,
            theme_memory: ThemeMemory::default(),
            focus,
            keymap: Keymap::defaults(),
            watches: Watches::default(),
            requests,
            data: built.data,
            data_queued: built.data_queued,
            settings_backend: built.settings_backend,
            readout: readout_state::ReadoutState::new(Arc::clone(&parts.ports.clock)),
            ports: parts.ports,
            notices: built.notices,
            backend: backend::watching(built.workspace),
            pane_area: built.pane_area,
            subscriptions: built.subscriptions,
        }
    }

    pub(super) fn begin(
        &mut self,
        queue: async_channel::Receiver<ShellRequest>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        window.focus(&self.focus, cx);
        self.announce_start(cx);
        self.feed_known_phases(window, cx);
        self.spawn_tasks(queue, window, cx);
        self.listen_for_swipes(window, cx);
        self.attach_agent_peer();
        self.watch_keymap();
        self.refresh(cx);
        self.forward_bindings(window, cx);
        self.watch_appearance(cx);
        self.follow_system_appearance(window.appearance(), cx);
        self.watch_pane_settings();
        self.answer_sidebar_menu(cx);
        self.flush_settings_on_quit(cx);
        self.update_landing(cx);
    }

    pub(crate) fn settings_backend(&self) -> Option<SettingsAdapter> {
        self.settings_backend.clone()
    }

    fn flush_settings_on_quit(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let quit = cx.on_app_quit(|this, _| {
            this.settings_backend
                .iter()
                .for_each(SettingsAdapter::flush);
            std::future::ready(())
        });
        self.subscriptions.push(quit);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::shell::shell_view::test_support::open_shell;

    #[gpui::test]
    fn a_new_shell_opens_without_a_modal_and_with_focus(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let (modal, focused) = opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                (shell.modal_open(cx), shell.focus.is_focused(window))
            });
        assert!(!modal, "modal");
        assert!(focused, "focus");
    }
}
