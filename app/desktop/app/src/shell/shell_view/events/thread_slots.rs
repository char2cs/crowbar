use protocol::{DisplayText, PaneId, ShellFrame};
use store::extensions::{SlotAction, ThreadSlots};

use crate::panes::tracking::open_chats::chat_panes;
use crate::shell::shell_state::host::slot_requests::SlotRequests;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn follow_thread_slots(&self) {
        self.relay_thread_slots(|_| true);
    }

    pub(crate) fn resend_thread_slots(
        &self,
        mounted: &[PaneId],
    ) {
        self.relay_thread_slots(|pane| mounted.contains(pane));
    }

    fn relay_thread_slots(
        &self,
        wanted: impl Fn(&PaneId) -> bool,
    ) {
        let panes = chat_panes(self.state.layout());
        let pushed = panes
            .into_iter()
            .filter(|(pane, _)| wanted(pane))
            .filter_map(|(pane, thread)| Some((pane, self.data.thread_slots(&thread)?)));
        pushed.for_each(|(pane, slots)| self.tell_thread_slots(&pane, slots));
    }

    pub(crate) fn tell_thread_slots(
        &self,
        pane: &PaneId,
        slots: ThreadSlots,
    ) {
        let frames = [
            ShellFrame::ThreadHeaderChips { items: slots.chips },
            ShellFrame::ThreadNotices {
                items: slots.notices,
            },
            ShellFrame::ComposerActions {
                items: slots.composer_actions,
            },
            ShellFrame::AttachmentTypes {
                items: slots.attachment_types,
            },
            ShellFrame::BlockRenderers {
                items: slots.block_renderers,
            },
        ];
        let failed = frames
            .iter()
            .filter_map(|frame| self.state.host().send(pane, frame).err());
        failed.for_each(|error| tracing::debug!(%error, "the thread slots could not be told yet"));
    }

    pub(crate) fn serve_slots(
        &self,
        mounted: &[PaneId],
        requests: SlotRequests,
    ) {
        self.serve_footer(mounted, &requests.footer_retries);
        self.resend_thread_slots(mounted);
        self.serve_slot_actions(requests.actions);
    }

    pub(crate) fn attach_followed(
        &self,
        followed: store::Outcome,
    ) {
        let store::Outcome::Attach {
            extension,
            type_id,
            blob_key,
        } = followed
        else {
            return;
        };
        let Some(pane) = self.clicked.borrow_mut().answered(&extension) else {
            return;
        };
        let (Ok(type_id), Ok(blob_key)) = (DisplayText::new(type_id), DisplayText::new(blob_key))
        else {
            return;
        };
        let frame = ShellFrame::ComposerAttach { type_id, blob_key };
        if let Err(error) = self.state.host().send(&pane, &frame) {
            tracing::debug!(%error, "the attachment could not be told to its composer");
        }
    }

    fn serve_slot_actions(
        &self,
        asked: Vec<(PaneId, SlotAction)>,
    ) {
        let panes = chat_panes(self.state.layout());
        let unrun = asked
            .into_iter()
            .filter(|(pane, action)| !self.run_slot_action(&panes, pane, action));
        unrun.for_each(|(pane, _)| {
            tracing::warn!(
                pane = pane.as_str(),
                "a slot action had no thread to run on"
            );
        });
    }

    fn run_slot_action(
        &self,
        panes: &[(PaneId, String)],
        pane: &PaneId,
        action: &SlotAction,
    ) -> bool {
        let thread = panes.iter().find(|(shown, _)| shown == pane);
        let ran = thread.is_some_and(|(_, thread)| self.data.run_slot_action(thread, action));
        if ran {
            self.clicked.borrow_mut().clicked(&action.extension, pane);
        }
        ran
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeMap;

    use protocol::{
        Chip, CommandId, ComposerAction, Contribution, DisplayText, ExtensionId, Segment,
        SlotItems, SlotTone,
    };
    use webview::Call;

    use super::*;
    use crate::shell::shell_view::test_support::{Opened, listed, register};

    fn told_to_the_page(opened: &Opened) -> Vec<String> {
        let calls = opened.mock.calls();
        let evals = calls.into_iter().filter_map(|call| match call {
            Call::Eval { script, .. } => Some(script.replace("\\\"", "\"")),
            _ => None,
        });
        evals.collect()
    }

    fn review_chip() -> Contribution<Chip> {
        let segment = Segment {
            text: DisplayText::new("+4").unwrap(),
            tone: SlotTone::Positive,
            mono: true,
        };
        let item = Chip {
            icon: None,
            segments: vec![segment],
            tooltip: None,
            action: None,
        };
        Contribution {
            extension_id: ExtensionId::new("git").unwrap(),
            item,
        }
    }

    fn new_drawing() -> Contribution<ComposerAction> {
        let item = ComposerAction {
            id: CommandId::new("draw.new").unwrap(),
            label: DisplayText::new("New drawing").unwrap(),
            icon: None,
            tooltip: None,
            enabled: true,
            checked: None,
            params: BTreeMap::new(),
        };
        Contribution {
            extension_id: ExtensionId::new("draw").unwrap(),
            item,
        }
    }

    #[gpui::test]
    fn the_chips_and_notices_of_a_thread_reach_its_page(cx: &mut gpui::TestAppContext) {
        let mut opened = listed(cx);
        let chat = opened.pane.clone();
        register(&mut opened, &chat);
        let slots = ThreadSlots {
            chips: SlotItems(vec![review_chip()]),
            notices: SlotItems(Vec::new()),
            composer_actions: SlotItems(vec![new_drawing()]),
            attachment_types: SlotItems(Vec::new()),
            block_renderers: SlotItems(Vec::new()),
        };
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.tell_thread_slots(&chat, slots);
        });
        let told = told_to_the_page(&opened);
        let expected = [
            r#""kind":"slot.thread-header.chips","items":[{"extensionId":"git","segments":[{"text":"+4","tone":"positive","mono":true}]}]"#,
            r#""kind":"slot.thread.notices","items":[]"#,
            r#""kind":"slot.composer.actions","items":[{"extensionId":"draw","id":"draw.new","label":"New drawing","enabled":true}]"#,
            r#""kind":"slot.attachment-types","items":[]"#,
            r#""kind":"slot.block-renderers","items":[]"#,
        ];
        for part in expected {
            assert!(told.iter().any(|script| script.contains(part)), "{part}");
        }
    }

    #[gpui::test]
    fn an_attachment_reaches_only_the_page_whose_click_started_the_action_and_only_once(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = listed(cx);
        let chat = opened.pane.clone();
        register(&mut opened, &chat);
        let attach = r#""kind":"slot.composer.attach","typeId":"drawing","blobKey":"blob-1""#;
        let counted = |opened: &Opened| {
            let told = told_to_the_page(opened);
            told.iter().filter(|script| script.contains(attach)).count()
        };
        let attach_of = |extension: &str| {
            let followed = store::Outcome::Attach {
                extension: extension.to_owned(),
                type_id: "drawing".to_owned(),
                blob_key: "blob-1".to_owned(),
            };
            opened.shell.read_with(&opened.window, |shell, _| {
                shell.attach_followed(followed);
            });
        };
        attach_of("draw");
        assert_eq!(counted(&opened), 0);
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.clicked.borrow_mut().clicked("draw", &chat);
        });
        attach_of("git");
        assert_eq!(counted(&opened), 0);
        attach_of("draw");
        assert_eq!(counted(&opened), 1);
        attach_of("draw");
        assert_eq!(counted(&opened), 1);
    }
}
