use gpui::App;

use super::ShellView;
use crate::automation::Modal;

impl ShellView {
    pub(crate) fn pane_host(&self) -> &panehost::PaneHost {
        self.state.host()
    }

    pub(crate) fn automation_is_native(
        &self,
        pane: &protocol::PaneId,
    ) -> bool {
        self.source.native().is_native(pane)
    }

    pub(crate) fn automation_sources(
        &self,
        cx: &App,
    ) -> crate::automation::Sources<'_> {
        crate::automation::Sources {
            state: &self.state,
            data: &self.data,
            sidebar: &self.sidebar,
            cover: self.automation_cover(cx),
            notices: &self.notices,
            modal: self.open_modal(cx),
            settings: self.open_settings(cx),
        }
    }

    fn open_settings(
        &self,
        cx: &App,
    ) -> Option<settingsview::Shown> {
        let pane = crate::panes::content::settings_panes::settings_of(
            self.state.layout(),
            &self.state.space(),
        )?;
        let view = self.source.native().settings().created(&pane)?;
        Some(view.read(cx).shown())
    }

    fn automation_cover(
        &self,
        cx: &App,
    ) -> Option<crate::automation::Cover> {
        use crate::automation::Cover;
        if self.startup.read(cx).covers() {
            return Some(Cover::Startup);
        }
        self.first_run.is_up().then_some(Cover::Onboarding)
    }

    fn open_modal(
        &self,
        cx: &App,
    ) -> Option<Modal> {
        let bare = |name: &'static str| Modal::named(name, Vec::new());
        self.new_thread
            .as_ref()
            .map(|_| bare("new-thread"))
            .or_else(|| self.pane_modal.as_ref().map(|_| bare("pane-modal")))
            .or_else(|| {
                let view = self.branch_import.as_ref()?;
                Some(Modal::named(
                    "branch-import",
                    view.read(cx).field_values(cx),
                ))
            })
            .or_else(|| {
                let view = self.remote_folders.as_ref()?;
                Some(Modal::named("remote-folders", view.read(cx).field_values()))
            })
            .or_else(|| {
                let view = self.folder_import.as_ref()?;
                Some(Modal::named(
                    "folder-import",
                    view.read(cx).field_values(cx),
                ))
            })
            .or_else(|| self.file_prompt.as_ref().map(|_| bare("file-prompt")))
            .or_else(|| self.prompted_modal(cx))
    }

    fn prompted_modal(
        &self,
        cx: &App,
    ) -> Option<Modal> {
        let bare = |name: &'static str| Modal::named(name, Vec::new());
        self.name_prompt
            .as_ref()
            .map(|(_, prompt)| Modal::named("name-prompt", prompt.read(cx).field_values(cx)))
            .or_else(|| {
                let view = self.pairing.as_ref()?;
                Some(Modal::named("pairing", view.read(cx).field_values(cx)))
            })
            .or_else(|| self.device_offer.as_ref().map(|_| bare("device-offer")))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::shell::shell_view::test_support::open_shell;

    #[gpui::test]
    fn a_settled_shell_shows_no_modal_and_no_cover(cx: &mut TestAppContext) {
        let opened = open_shell(cx);
        let (modal, cover) = opened.shell.read_with(&opened.window, |shell, cx| {
            (
                shell.open_modal(cx).is_some(),
                shell.automation_cover(cx).is_some(),
            )
        });
        assert!(!modal, "modal");
        assert!(!cover, "cover");
    }
}
