use gpui::Context;
use protocol::{DisplayText, PaneId, Params, ShellFrame};
use store::extensions::{SlotAction, ThreadSlots};

use crate::panes::strip::tracking::focus::open_chats::chat_panes;
use crate::shell::shell_state::bridge::host::event::slot_requests::SlotRequests;
use crate::shell::shell_view::ShellView;

fn opened_with(action: &SlotAction) -> Params {
    let mut params = action.params.iter();
    let named = params.try_fold(Params::default(), |params, (key, value)| {
        params.with(key.as_str(), value.as_str())
    });
    named.unwrap_or_else(|error| {
        tracing::warn!(%error, "a slot action's params were refused");
        Params::default()
    })
}

impl ShellView {
    pub(crate) fn follow_thread_slots(&self) {
        self.relay_thread_slots(|_| true);
    }

    fn resend_thread_slots(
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

    fn tell_thread_slots(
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
        &mut self,
        mounted: &[PaneId],
        requests: SlotRequests,
        cx: &mut Context<'_, Self>,
    ) {
        self.serve_footer(mounted, &requests.footer_retries);
        self.resend_thread_slots(mounted);
        self.serve_slot_actions(requests.actions, cx);
    }

    pub(crate) fn attach_followed(
        &self,
        followed: store::Outcome,
    ) {
        let store::Outcome::Attach {
            pane,
            type_id,
            blob_key,
        } = followed
        else {
            return;
        };
        let shown = chat_panes(self.state.layout());
        let Some(pane) = shown
            .into_iter()
            .find_map(|(shown, _)| (shown.as_str() == pane).then_some(shown))
        else {
            return;
        };
        match (DisplayText::new(type_id), DisplayText::new(blob_key)) {
            (Ok(type_id), Ok(blob_key)) => {
                let frame = ShellFrame::ComposerAttach { type_id, blob_key };
                self.tell_attachment(&pane, &frame);
            },
            (type_id, blob_key) => {
                let error = type_id.err().or(blob_key.err());
                tracing::warn!(
                    ?error,
                    "an attachment with an unusable type or blob was dropped"
                );
            },
        }
    }

    fn tell_attachment(
        &self,
        pane: &PaneId,
        frame: &ShellFrame,
    ) {
        if let Err(error) = self.state.host().send(pane, frame) {
            tracing::debug!(%error, "the attachment could not be told to its composer");
        }
    }

    fn serve_slot_actions(
        &mut self,
        asked: Vec<(PaneId, SlotAction)>,
        cx: &mut Context<'_, Self>,
    ) {
        for (pane, action) in asked {
            self.serve_slot_action(&pane, &action, cx);
        }
    }

    fn serve_slot_action(
        &mut self,
        pane: &PaneId,
        action: &SlotAction,
        cx: &mut Context<'_, Self>,
    ) {
        let declared = self.keymap.extension_command(&action.action);
        let opens_nothing = declared.is_some_and(|command| command.opens.is_none());
        let named = (action.action.as_str(), opened_with(action));
        if !opens_nothing && self.run_named_from(pane, named, cx) {
            return;
        }
        let panes = chat_panes(self.state.layout());
        if !self.run_slot_action(&panes, pane, action) {
            tracing::warn!(
                pane = pane.as_str(),
                "a slot action had no thread to run on"
            );
        }
    }

    fn run_slot_action(
        &self,
        panes: &[(PaneId, String)],
        pane: &PaneId,
        action: &SlotAction,
    ) -> bool {
        let thread = panes.iter().find(|(shown, _)| shown == pane);
        let window = self.follower_of(self.seat_of_pane(pane));
        thread.is_some_and(|(_, thread)| {
            let asked = (pane.as_str(), thread.as_str(), window);
            self.data.run_slot_action(asked, action)
        })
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
    use std::sync::Arc;

    use daemonapi::FakeDaemon;
    use protocol::PaneFrame;

    use crate::shell::shell_view::drive::events::input::two_chats::TwoChats;
    use crate::shell::shell_view::test_support::{Opened, SPACE, listed, register, view_of};
    use crate::shell::shell_view::test_support::{
        open_shell_to, panes_of, register_chat, tell_shell,
    };
    use crate::system::test_support::GIT_REVIEW;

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

    fn two_chat_panes(cx: &mut gpui::TestAppContext) -> TwoChats {
        let mut opened = listed(cx);
        let panes = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_chat((SPACE, "t1"), "t1");
            shell.data.list_chat((SPACE, "t2"), "t2");
            shell.data.sync_projects();
            crate::system::test_support::open_chat(&mut shell.state, "t1");
            crate::system::test_support::open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
            shell.state.showing().map(layout::Tab::pane_ids)
        });
        opened.window.run_until_parked();
        let panes = panes.expect("a tab");
        for pane in &panes {
            register(&mut opened, pane);
        }
        TwoChats {
            opened,
            first: panes[0].clone(),
            second: panes[1].clone(),
        }
    }

    fn attach_frames(
        opened: &Opened,
        view: webview::Id,
    ) -> usize {
        let attach = r#""kind":"slot.composer.attach","typeId":"drawing","blobKey":"blob-1""#;
        let calls = opened.mock.calls();
        let evals = calls.into_iter().filter_map(|call| match call {
            Call::Eval { id, script } if id == view => Some(script.replace("\\\"", "\"")),
            _ => None,
        });
        evals.filter(|script| script.contains(attach)).count()
    }

    fn attach_to(
        opened: &Opened,
        pane: &PaneId,
    ) {
        let followed = store::Outcome::Attach {
            pane: pane.as_str().to_owned(),
            type_id: "drawing".to_owned(),
            blob_key: "blob-1".to_owned(),
        };
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.attach_followed(followed);
        });
    }

    #[gpui::test]
    fn an_attachment_reaches_only_the_pane_the_action_was_run_for(cx: &mut gpui::TestAppContext) {
        let TwoChats {
            mut opened,
            first,
            second,
        } = two_chat_panes(cx);
        let (first_view, second_view) =
            (view_of(&mut opened, &first), view_of(&mut opened, &second));
        attach_to(&opened, &first);
        assert_eq!(attach_frames(&opened, first_view), 1);
        assert_eq!(attach_frames(&opened, second_view), 0);
    }

    #[gpui::test]
    fn an_attachment_for_a_pane_that_is_no_longer_shown_reaches_no_page(
        cx: &mut gpui::TestAppContext
    ) {
        let TwoChats {
            mut opened,
            first,
            second,
        } = two_chat_panes(cx);
        let views = (view_of(&mut opened, &first), view_of(&mut opened, &second));
        let closed = PaneId::new("gone").unwrap();
        attach_to(&opened, &closed);
        assert_eq!(attach_frames(&opened, views.0), 0);
        assert_eq!(attach_frames(&opened, views.1), 0);
    }

    const DRAWS: &str = r#"{"extensions":[{"id":"draw","name":"Draw","blockRenderers":[{"lang":"drawing","entry":"ui/block.html"}]}]}"#;

    fn switch_drawing(
        opened: &mut Opened,
        desired: &str,
    ) {
        let records = format!(
            r#"{{"extensions":[{{"id":"draw","desired":"{desired}","state":"running"}}],"safeMode":{{"active":false,"blamed":[]}}}}"#
        );
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell
                .data
                .list_extension_folder((SPACE, "f"), (DRAWS, &records));
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
    }

    fn renderers_last_told(opened: &Opened) -> String {
        let told = told_to_the_page(opened);
        let last = told
            .into_iter()
            .rev()
            .find(|script| script.contains("slot.block-renderers"));
        last.expect("the list was sent")
    }

    fn loads(opened: &Opened) -> usize {
        let calls = opened.mock.calls().into_iter();
        calls
            .filter(|call| matches!(call, Call::Navigate { .. }))
            .count()
    }

    #[gpui::test]
    fn switching_an_extension_off_takes_its_renderer_from_the_chat_page_without_a_reload(
        cx: &mut gpui::TestAppContext
    ) {
        let TwoChats { mut opened, .. } = two_chat_panes(cx);
        switch_drawing(&mut opened, "enabled");
        assert!(renderers_last_told(&opened).contains(r#""lang":"drawing""#));
        let loaded = loads(&opened);
        switch_drawing(&mut opened, "disabled");
        assert!(
            renderers_last_told(&opened).contains(r#""kind":"slot.block-renderers","items":[]"#)
        );
        assert_eq!(loads(&opened), loaded, "no page was loaded again");
    }

    fn chip_pressed(
        cx: &mut gpui::TestAppContext,
        action: &str,
    ) -> (Opened, Arc<FakeDaemon>) {
        chip_pressed_where(cx, action, |_| {})
    }

    fn chip_pressed_where(
        cx: &mut gpui::TestAppContext,
        action: &str,
        prepare: impl FnOnce(&mut Opened),
    ) -> (Opened, Arc<FakeDaemon>) {
        let daemon = FakeDaemon::shared();
        daemon.ok("POST", "/v1/ext/git/action", r#"{"value":""}"#);
        let (mut opened, _) = open_shell_to(cx, &daemon);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE]);
            shell.data.list_chat((SPACE, "t1"), "t1");
        });
        register_chat(&mut opened);
        prepare(&mut opened);
        let frame = PaneFrame::SlotAction {
            extension_id: ExtensionId::new("git").unwrap(),
            action: CommandId::new(action).unwrap(),
            params: [("file".to_owned(), "a.rs".to_owned())].into(),
        };
        let pane = opened.pane.clone();
        tell_shell(&mut opened, (&pane, frame));
        let sent = opened.streams.spawn(async {});
        opened.streams.block_on(sent).unwrap();
        (opened, daemon)
    }

    fn actions_posted(daemon: &FakeDaemon) -> Vec<serde_json::Value> {
        let seen = daemon.seen().into_iter();
        seen.filter(|seen| seen.method == "POST")
            .filter_map(|seen| seen.body)
            .collect()
    }

    fn reviews(opened: &Opened) -> Vec<Option<String>> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let layout = shell.state.layout();
            let shown = panes_of(shell, GIT_REVIEW).into_iter();
            shown
                .filter_map(|pane| layout.pane(&pane))
                .map(|instance| instance.params.get("file").map(str::to_owned))
                .collect()
        })
    }

    #[gpui::test]
    fn a_chip_naming_a_command_opens_its_tab_with_the_params_and_posts_nothing(
        cx: &mut gpui::TestAppContext
    ) {
        let (opened, daemon) = chip_pressed(cx, "git.openReview");
        assert_eq!(reviews(&opened), [Some("a.rs".to_owned())]);
        assert_eq!(actions_posted(&daemon), Vec::<serde_json::Value>::new());
    }

    const COMMANDS: &str = r#"{"extensions":[{"id":"git","name":"Git","commands":[{"id":"git.sync","title":"Sync","when":["space"]}]}]}"#;

    fn declare_sync(opened: &mut Opened) {
        let records = r#"{"extensions":[{"id":"git","desired":"enabled","state":"running"}],"safeMode":{"active":false,"blamed":[]}}"#;
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell
                .data
                .list_extension_folder((SPACE, "f"), (COMMANDS, records));
            shell.on_data_changed(cx);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_chip_naming_a_command_that_opens_nothing_keeps_its_params_and_thread(
        cx: &mut gpui::TestAppContext
    ) {
        let (opened, daemon) = chip_pressed_where(cx, "git.sync", declare_sync);
        let declared = opened.shell.read_with(&opened.window, |shell, _| {
            shell.keymap.extension_command("git.sync").is_some()
        });
        assert!(declared, "the command is one the keymap lists");
        let posted = actions_posted(&daemon);
        assert_eq!(posted.len(), 1, "{posted:?}");
        assert_eq!(posted[0]["threadId"], "t1");
        assert_eq!(posted[0]["values"], serde_json::json!({"file": "a.rs"}));
    }

    #[gpui::test]
    fn a_chip_naming_a_plain_action_posts_it_for_the_thread_as_the_user(
        cx: &mut gpui::TestAppContext
    ) {
        let (opened, daemon) = chip_pressed(cx, "git.sync");
        let posted = actions_posted(&daemon);
        assert_eq!(posted.len(), 1, "{posted:?}");
        assert_eq!(posted[0]["threadId"], "t1");
        assert_eq!(posted[0]["origin"], "user");
        assert_eq!(reviews(&opened), Vec::<Option<String>>::new());
    }
}
