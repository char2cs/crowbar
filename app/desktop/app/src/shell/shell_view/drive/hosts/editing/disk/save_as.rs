use gpui::{AppContext as _, Context, Window};
use protocol::{DocumentPath, PaneId};
use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::panes::strip::ide::tab::tab_looks::UNTITLED;
use crate::panes::surface::editor::document::editor_panes::{Adoption, SaveAsPanes};
use crate::panes::surface::editor::document::saved_file::SavedFile;
use crate::shell::dialogs::prompt::prompts::name::name_event::NameEvent;
use crate::shell::dialogs::prompt::prompts::name::name_prompt::{NamePrompt, SAVE_AS};
use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::request_queue::send;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn save_document(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.source.native().editors().untitled_chat(pane).is_some() {
            return self.ask_save_as(pane, window, cx);
        }
        self.source.native().editors().save(pane, window, cx);
    }

    fn ask_save_as(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.covered(cx) {
            return self.abandon_save(pane);
        }
        match self.name_prompt.as_ref().map(|(asked, _)| asked == pane) {
            Some(true) => return,
            Some(false) => return self.abandon_save(pane),
            None => {},
        }
        let prompt = cx.new(|cx| NamePrompt::new((UNTITLED, SAVE_AS), window, cx));
        self.subscriptions.push(
            cx.subscribe_in(&prompt, window, |this, _, event, window, cx| {
                this.on_save_as_prompt(event, window, cx);
            }),
        );
        self.name_prompt = Some((pane.clone(), prompt));
        cx.notify();
    }

    fn on_save_as_prompt(
        &mut self,
        event: &NameEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((pane, _)) = &self.name_prompt else {
            return;
        };
        let pane = pane.clone();
        cx.notify();
        let NameEvent::Confirmed(target) = event else {
            return self.drop_save_as(&pane, window, cx);
        };
        if target.is_empty() {
            return self.drop_save_as(&pane, window, cx);
        }
        self.check_untitled_as(&pane, target, (window, cx));
    }

    fn drop_save_as(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.close_save_as(pane, window, cx);
        self.abandon_save(pane);
    }

    pub(super) fn close_save_as(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.name_prompt = None;
        self.source.native().focus(pane, window, cx);
        cx.notify();
    }

    fn check_untitled_as(
        &mut self,
        pane: &PaneId,
        target: &str,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        let Some(chat) = self.source.native().editors().untitled_chat(pane) else {
            return self.drop_save_as(pane, window, cx);
        };
        let path = match DocumentPath::new(target) {
            Ok(path) => path,
            Err(error) => {
                self.close_save_as(pane, window, cx);
                return self.refuse_save(pane, error.to_string(), cx);
            },
        };
        let holders = self.source.native().editors().holders((&chat, &path));
        if holders
            .iter()
            .any(|holder| self.state.dirty().contains(holder))
        {
            let said = ToastContent::new(ToastKind::Error, held_by(&path));
            self.show_keyed(&format!("save:{pane}"), (said, ToastLifetime::Auto), cx);
            return self.drop_save_as(pane, window, cx);
        }
        self.source.native().editors().check_name(pane, &path);
    }

    pub(crate) fn adopt_saved_as(
        &mut self,
        (pane, saved): (&PaneId, &SavedFile),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.source.native().editors().untitled_chat(pane) else {
            send(&self.requests, ShellRequest::ResumeClosing);
            return self.abandon_save(pane);
        };
        let target = (chat.as_str(), &saved.path);
        let holder = self.state.file_pane(target);
        let held = holder.as_ref().map(|holder| SaveAsPanes {
            holder,
            untitled: pane,
        });
        let left_unsaved = match held {
            None => self.rebind_untitled((pane, saved), target, cx),
            Some(both) => self.adopt_into(both, saved, cx),
        };
        self.refresh(cx);
        if left_unsaved {
            self.abandon_save(pane);
        }
        self.request_next_save_as();
        send(&self.requests, ShellRequest::ResumeClosing);
    }

    fn rebind_untitled(
        &mut self,
        (untitled, saved): (&PaneId, &SavedFile),
        target: (&str, &DocumentPath),
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let Some(shown) = self.state.replace_untitled(untitled, target) else {
            return true;
        };
        let editors = self.source.native().editors();
        editors.rebind((untitled, shown.clone()), saved, cx);
        let typed_since = editors.is_dirty(&shown, cx);
        if typed_since {
            self.state.mark_dirty(shown);
        }
        typed_since
    }

    fn adopt_into(
        &mut self,
        both: SaveAsPanes<'_>,
        saved: &SavedFile,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let SaveAsPanes { holder, untitled } = both;
        let editors = self.source.native().editors();
        let Some(chat) = editors.untitled_chat(untitled) else {
            return true;
        };
        let adoption = editors.adopt((both, saved), cx);
        self.disk_taken(holder, adoption.took(), cx);
        let Adoption::Replaces(_) = adoption else {
            return true;
        };
        self.state.replace_untitled(untitled, (&chat, &saved.path));
        self.source.native().editors().is_dirty(holder, cx)
    }
}

fn held_by(path: &DocumentPath) -> String {
    format!("Save or discard changes in {} first", name_of(path))
}

pub(super) fn name_of(path: &DocumentPath) -> &str {
    path.as_str().rsplit('/').next().unwrap_or(path.as_str())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_refusal_names_the_open_file_by_its_name() {
        let cases = [
            (
                "src/pricing.ts",
                "Save or discard changes in pricing.ts first",
            ),
            ("notes.md", "Save or discard changes in notes.md first"),
        ];
        for (path, expected) in cases {
            assert_eq!(held_by(&DocumentPath::new(path).unwrap()), expected);
        }
    }
}
