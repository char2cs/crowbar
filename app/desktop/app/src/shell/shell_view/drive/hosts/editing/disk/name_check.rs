use editorview::{FileNotice, name_taken};
use gpui::{Context, Window};
use protocol::{DocumentPath, PaneId};
use ui::ToastLifetime;

use crate::shell::dialogs::prompt::prompts::name::name_prompt::NamePrompt;
use crate::shell::shell_view::ShellView;

impl ShellView {
    fn still_named(
        &self,
        (pane, path): (&PaneId, &DocumentPath),
        cx: &gpui::App,
    ) -> Option<gpui::Entity<NamePrompt>> {
        let (asked, prompt) = self.name_prompt.as_ref()?;
        let same = asked == pane && prompt.read(cx).typed(cx) == path.as_str();
        same.then(|| prompt.clone())
    }

    pub(crate) fn write_untitled_as(
        &mut self,
        (pane, path): (&PaneId, &DocumentPath),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.still_named((pane, path), cx).is_none() {
            return;
        }
        self.close_save_as(pane, window, cx);
        self.source.native().editors().save_as(pane, path, cx);
    }

    pub(crate) fn refuse_taken_name(
        &self,
        (pane, path): (&PaneId, &DocumentPath),
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(prompt) = self.still_named((pane, path), cx) {
            let said = name_taken(path);
            prompt.update(cx, |prompt, cx| prompt.refuse(said, cx));
        }
    }

    pub(crate) fn say_name_unchecked(
        &mut self,
        pane: &PaneId,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        let said = FileNotice::SaveFailed { reason }.content();
        self.show_keyed(&format!("save:{pane}"), (said, ToastLifetime::Auto), cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_view::test_support::open_shell;

    #[gpui::test]
    fn a_name_that_could_not_be_checked_is_told(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let told = opened.shell.update(&mut opened.window, |shell, cx| {
            let before = shell.notices.read(cx).len();
            let pane = PaneId::new("p1").unwrap();
            shell.say_name_unchecked(&pane, "offline".to_owned(), cx);
            shell.notices.read(cx).len() - before
        });
        assert_eq!(told, 1);
    }
}
