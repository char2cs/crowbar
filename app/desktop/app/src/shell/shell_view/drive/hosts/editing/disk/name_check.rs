use gpui::{Context, Window};
use protocol::{DocumentPath, PaneId};

use crate::shell::dialogs::prompt::prompts::name::name_prompt::NamePrompt;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::hosts::editing::disk::save_as::name_of;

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
            let said = taken_words(path);
            prompt.update(cx, |prompt, cx| prompt.refuse(said, cx));
        }
    }
}

fn taken_words(path: &DocumentPath) -> String {
    format!("{} already exists", name_of(path))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_taken_name_is_told_as_a_rename_onto_it_is() {
        let path = DocumentPath::new("src/pricing.ts").unwrap();
        assert_eq!(taken_words(&path), "pricing.ts already exists");
    }
}
