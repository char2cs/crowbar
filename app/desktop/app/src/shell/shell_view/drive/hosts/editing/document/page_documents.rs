use gpui::{Context, Window};
use protocol::{PaneId, ShellFrame};

use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::editor::document::editor_panes::PaneView;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn serve_page_documents(
        &self,
        mounted: &[PaneId],
        documents: Vec<DocumentRequest>,
        cx: &Context<'_, Self>,
    ) {
        for pane in mounted {
            self.send_page_text(pane, cx);
        }
        for request in documents {
            send(&self.requests, ShellRequest::Document(request));
        }
    }

    pub(crate) fn send_page_text(
        &self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        let Some((text, revision)) = editors.page_text(pane, cx) else {
            return;
        };
        if let Err(error) = self
            .state
            .host()
            .send(pane, &ShellFrame::DocumentText { text, revision })
        {
            tracing::warn!(%error, %pane, "a file pane's page could not be sent its text");
        }
    }

    pub(crate) fn send_preview_texts(
        &self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) {
        for preview in self.source.native().editors().previews_of(pane) {
            self.send_page_text(&preview, cx);
        }
    }

    pub(crate) fn take_page_text(
        &mut self,
        (pane, edit): (&PaneId, &(String, u64)),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let editors = self.source.native().editors();
        let took = editors.take_page_text((pane, (&edit.0, edit.1)), window, cx);
        self.disk_taken(pane, took, cx);
        self.send_preview_texts(pane, cx);
    }

    pub(super) fn show_pane_view(
        &mut self,
        pane: &PaneId,
        view: PaneView,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.source.native().editors().show(pane, view) {
            return;
        }
        self.state
            .apply(vec![layout::Command::FocusPane { pane: pane.clone() }]);
        self.refresh(cx);
    }

    pub(super) fn open_file_preview(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((chat, file, preview)) = self.source.native().editors().preview_of(pane) else {
            return;
        };
        let focus = layout::Command::FocusPane { pane: pane.clone() };
        self.state.apply(vec![focus]);
        self.open_spec(PaneSpec::preview(&chat, (&file, preview)), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::panes::surface::kinds::core::core_panes::EDITOR;
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::test_support::open_shell;
    use crate::shell::shell_view::test_support::panes_of;

    #[gpui::test]
    fn the_preview_button_opens_the_file_s_preview_beside_its_editor(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        let views = shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.open_spec(PaneSpec::editor("t1", "README.md"), cx);
            let file = panes_of(shell, EDITOR).remove(0);
            shell.open_file_preview(&file, cx);
            let layout = shell.state.layout();
            let view_of = |pane: &protocol::PaneId| {
                let instance = layout.pane(pane)?;
                instance.params.get("view").map(str::to_owned)
            };
            panes_of(shell, EDITOR)
                .iter()
                .map(view_of)
                .collect::<Vec<_>>()
        });
        assert_eq!(views, [None, Some("preview".to_owned())]);
    }
}
