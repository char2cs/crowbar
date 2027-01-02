use gpui::{Context, Window};
use panehost::chat_params;
use store::Outcome as DataOutcome;

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(in crate::shell::shell_view) fn open_told(
        &mut self,
        told: DataOutcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match told {
            DataOutcome::OpenChat { chat, project } => self.open_made((chat, project), cx),
            DataOutcome::OpenDraft(draft) | DataOutcome::ComposeChat(draft) => {
                self.following_focus(cx, |this, cx| this.open_new_thread(&draft, window, cx));
            },
            _ => {},
        }
    }

    pub(in crate::shell::shell_view) fn pair(
        &mut self,
        told: &DataOutcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match told {
            DataOutcome::PairHost => self.show_pairing(window, cx),
            DataOutcome::AddDevice => self.show_device_offer(cx),
            _ => {},
        }
    }

    pub(in crate::shell::shell_view) fn rows_told(
        &mut self,
        told: DataOutcome,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match told {
            DataOutcome::RemovalRefused { row, reason } => {
                self.removal_refused(&row, reason, (window, cx));
            },
            DataOutcome::AlsoRemoved { titles } => self.tell_also_removed(&titles, cx),
            DataOutcome::RowKept(row) => self.row_kept(&row, cx),
            _ => {},
        }
    }

    fn open_made(
        &mut self,
        (chat, project): (String, String),
        cx: &mut Context<'_, Self>,
    ) {
        self.following_focus(cx, |this, cx| {
            this.open_chat(chat_params(&chat), Some(&project), cx);
            this.reveal_made(&chat, cx);
        });
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::shell::shell_view::test_support::{SPACE, listed, tabs};

    #[gpui::test]
    fn an_outcome_naming_a_chat_opens_it_in_a_tab_of_its_own(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let before = tabs(&mut opened).len();
        let told = DataOutcome::OpenChat {
            chat: "t9".into(),
            project: SPACE.into(),
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.open_told(told, window, cx);
        });
        opened.window.run_until_parked();
        assert_eq!(tabs(&mut opened).len(), before + 1);
    }
}
