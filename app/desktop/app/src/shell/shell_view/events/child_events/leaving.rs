use gpui::Context;
use layout::Command;

use crate::panes::tracking::close_guard::split_unsaved;
use crate::shell::dialogs::unsaved::close_request::CloseRequest;
use crate::shell::dialogs::unsaved::closing::Closing;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn close_held(
        &mut self,
        rows: &[sidebar::RowId],
        cx: &mut Context<'_, Self>,
    ) {
        let chats: Vec<String> = rows.iter().map(|row| row.as_str().to_owned()).collect();
        self.close_leaving((&chats, &[]), Closing::Panes, cx);
    }

    pub(crate) fn close_departed(
        &mut self,
        left: (&[String], &[String]),
        cx: &mut Context<'_, Self>,
    ) {
        self.close_leaving(left, Closing::Departed, cx);
        self.state.forget_closed_in(left.1);
    }

    fn close_leaving(
        &mut self,
        (chats, spaces): (&[String], &[String]),
        closing: fn(Vec<Command>) -> Closing,
        cx: &mut Context<'_, Self>,
    ) {
        let on_screen = self.layout.read(cx).shown_tab();
        let on_screen = on_screen.and_then(|tab| Some((tab, self.owner_of(tab)?)));
        let scope = self.tab_scope();
        let commands = self.state.departing((chats, spaces), scope);
        let layout = self.state.layout();
        let (saved, unsaved) = split_unsaved(layout, commands, &self.state.dirty());
        if !saved.is_empty() {
            self.apply_guarded(saved, cx);
        }
        if let Some(shown) = on_screen {
            self.keep_showing(shown, cx);
        }
        if unsaved.is_empty() {
            return;
        }
        let request = CloseRequest {
            closing: closing(unsaved),
            gone: spaces.to_vec(),
        };
        self.guard(request, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::PaneId;

    use super::*;
    use crate::panes::kinds::core_panes;
    use crate::panes::kinds::pane_spec::PaneSpec;
    use crate::panes::tracking::open_chats;
    use crate::shell::dialogs::unsaved::close_choice::CloseChoice;
    use crate::shell::shell_view::tests::{Opened, open_shell, open_started_shell};

    #[derive(Clone, Copy, Debug)]
    enum Leaving {
        HeldForDeletion,
        Departed,
    }

    const LEAVING_CASES: [(Leaving, CloseChoice, bool); 4] = [
        (Leaving::HeldForDeletion, CloseChoice::Cancel, true),
        (Leaving::HeldForDeletion, CloseChoice::Discard, false),
        (Leaving::Departed, CloseChoice::Cancel, true),
        (Leaving::Departed, CloseChoice::Discard, false),
    ];

    #[gpui::test]
    fn a_departed_space_leaves_no_tab_to_reopen(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let reopenable = opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.open_settings();
            let space = shell.state.space();
            shell.close_departed((&["t1".to_owned()], &[space]), cx);
            opened.space.delete("t1");
            shell.state.reopenable()
        });
        assert!(!reopenable);
    }

    fn with_an_unsaved_file_and_a_second_chat(opened: &mut Opened) -> [PaneId; 3] {
        let chat = opened.pane.clone();
        opened.shell.update(&mut opened.window, |shell, cx| {
            let spec = PaneSpec::editor("t1", "src/a.rs").unwrap();
            shell.state.open_spec(spec.clone());
            let file = shell.state.document_pane(&spec).unwrap();
            shell.state.mark_dirty(file.clone());
            crate::test_support::open_chat_beside(&mut shell.state, "t2");
            let second = open_chats::panes_showing(shell.state.layout(), &["t2".to_owned()]);
            shell.refresh(cx);
            [chat, file, second[0].clone()]
        })
    }

    fn still_open(
        opened: &Opened,
        panes: &[PaneId; 3],
    ) -> [bool; 3] {
        let layout = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.layout().clone());
        panes.each_ref().map(|pane| layout.pane(pane).is_some())
    }

    fn leave(
        shell: &mut ShellView,
        leaving: Leaving,
        cx: &mut Context<'_, ShellView>,
    ) {
        match leaving {
            Leaving::HeldForDeletion => shell.close_held(&["t1".into(), "t2".into()], cx),
            Leaving::Departed => {
                shell.close_departed((&["t1".to_owned(), "t2".to_owned()], &[]), cx);
            },
        }
    }

    fn answer(
        opened: &mut Opened,
        choice: CloseChoice,
    ) {
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.choose_closing(choice, window, cx);
        });
    }

    #[gpui::test]
    fn chats_leaving_close_their_saved_panes_at_once_and_ask_only_about_unsaved_ones(
        cx: &mut TestAppContext
    ) {
        for (leaving, choice, kept) in LEAVING_CASES {
            let mut opened = open_shell(cx);
            let panes = with_an_unsaved_file_and_a_second_chat(&mut opened);
            let shell = opened.shell.clone();
            shell.update(&mut opened.window, |shell, cx| leave(shell, leaving, cx));
            let asking = still_open(&opened, &panes);
            assert_eq!(asking, [true, true, false], "{leaving:?} {choice:?}");
            answer(&mut opened, choice);
            let answered = still_open(&opened, &panes);
            assert_eq!(answered, [kept, kept, false], "{leaving:?} {choice:?}");
        }
    }

    fn composer_in(space: &str) -> Command {
        let instance = layout::PaneInstance {
            pane_id: PaneId::new("composing").unwrap(),
            type_id: core_panes::chat_type().unwrap(),
            params: core_panes::chat_params("t4").unwrap(),
            state: protocol::PaneState::default(),
        };
        Command::Compose {
            space: layout::SpaceId::new(space),
            instance,
        }
    }

    fn with_an_unsaved_file_in_another_space(opened: &mut Opened) -> PaneId {
        opened.space.know(("t3", "p2"));
        let space = std::rc::Rc::clone(&opened.space);
        opened.shell.update(&mut opened.window, |shell, cx| {
            space.select("p2");
            crate::test_support::open_chat(&mut shell.state, "t3");
            let spec = PaneSpec::editor("t3", "src/b.rs").unwrap();
            shell.state.open_spec(spec.clone());
            let file = shell.state.document_pane(&spec).unwrap();
            shell.state.mark_dirty(file.clone());
            shell.state.apply(vec![composer_in("p2")]);
            space.select("p1");
            shell.refresh(cx);
            file
        })
    }

    fn alerts_asked(opened: &Opened) -> usize {
        let asked = |call: &&webview::Call| matches!(call, webview::Call::AskAlert { .. });
        opened.mock.calls().iter().filter(asked).count()
    }

    const PROJECT_CASES: [(usize, bool); 2] = [(0, true), (1, false)];

    type Seen = (usize, Option<String>, bool);

    fn seen_by(
        shell: &ShellView,
        file: &PaneId,
    ) -> Seen {
        let layout = shell.state.layout();
        let tab = layout.tab_of(file);
        let shown = shell.state.showing().map(layout::Tab::id);
        let space = tab.map(|tab| tab.space().to_owned());
        let in_view = shown == tab.map(layout::Tab::id);
        (layout.composers().count(), space, in_view)
    }

    fn asking_about(
        opened: &Opened,
        file: &PaneId,
    ) -> Seen {
        let shell = &opened.shell;
        shell.read_with(&opened.window, |shell, _| seen_by(shell, file))
    }

    fn delete_the_other_project(opened: &mut Opened) {
        let (chats, spaces) = (["t3".to_owned()], ["p2".to_owned()]);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.close_departed((&chats, &spaces), cx);
        });
    }

    #[gpui::test]
    fn a_project_leaving_with_its_chat_asks_once_and_keeps_what_it_asks_about_in_view(
        cx: &mut TestAppContext
    ) {
        for (button, kept) in PROJECT_CASES {
            let mut opened = open_started_shell(cx);
            let file = with_an_unsaved_file_in_another_space(&mut opened);
            let before = alerts_asked(&opened);
            opened.mock.press_button(button);
            delete_the_other_project(&mut opened);
            let asking = asking_about(&opened, &file);
            assert_eq!(asking, (0, Some("p1".to_owned()), true), "button {button}");
            opened.window.run_until_parked();
            assert_eq!(alerts_asked(&opened) - before, 1, "one question");
            let open = asking_about(&opened, &file).1.is_some();
            assert_eq!(open, kept, "button {button}");
        }
    }

    #[derive(Debug, Clone, Copy, PartialEq)]
    enum Handed {
        Saved,
        Unsaved,
        UnsavedElsewhere,
    }

    fn unsaved_file_of_t1(shell: &mut ShellView) -> PaneId {
        let spec = PaneSpec::editor("t1", "src/a.rs").unwrap();
        shell.state.open_spec(spec.clone());
        let file = shell.state.document_pane(&spec).unwrap();
        shell.state.mark_dirty(file.clone());
        file
    }

    type Left = (Option<String>, Option<String>, bool, bool);

    fn remove_the_owner_of_a_shared_tab(
        cx: &mut TestAppContext,
        handed: Handed,
    ) -> Left {
        let mut opened = crate::shell::shell_view::test_support::listed(cx);
        for (chat, space) in [("t1", "p1"), ("t2", "p2"), ("t3", "p2")] {
            opened.space.know((chat, space));
        }
        let space = std::rc::Rc::clone(&opened.space);
        opened.shell.update(&mut opened.window, |shell, cx| {
            space.select("p2");
            crate::test_support::open_chat(&mut shell.state, "t3");
            space.select("p1");
            let shared = shell.state.layout().tabs()[0].id();
            crate::test_support::open_chat_beside(&mut shell.state, "t2");
            let layout = shell.state.layout();
            let survivor = open_chats::panes_showing(layout, &["t2".to_owned()]).remove(0);
            let file = (handed != Handed::Saved).then(|| unsaved_file_of_t1(shell));
            let on_screen = match handed {
                Handed::UnsavedElsewhere => "p2",
                Handed::Saved | Handed::Unsaved => "p1",
            };
            space.select(on_screen);
            shell.refresh(cx);
            space.select("p2");
            shell.close_departed((&["t1".to_owned()], &["p1".to_owned()]), cx);
            let layout = shell.state.layout();
            let shown = shell.state.showing().map(layout::Tab::id);
            let owner = layout.tab_of(&survivor).map(|tab| tab.space().to_owned());
            let in_view = |pane| layout.tab_of(pane).map(layout::Tab::id) == shown;
            let asked_in_view = file.as_ref().is_none_or(in_view);
            let chosen = shell.data.active_project();
            (owner, chosen, shown == Some(shared), asked_in_view)
        })
    }

    #[gpui::test]
    fn removing_the_space_that_owns_the_tab_on_screen_follows_the_survivor(
        cx: &mut TestAppContext
    ) {
        for handed in [Handed::Saved, Handed::Unsaved] {
            let left = remove_the_owner_of_a_shared_tab(&mut *cx, handed);
            let heir = Some("p2".to_owned());
            assert_eq!(left, (heir.clone(), heir, true, true), "{handed:?}");
        }
    }

    #[gpui::test]
    fn a_handed_over_tab_off_screen_never_hides_what_is_asked_about(cx: &mut TestAppContext) {
        let (_, _, shared, asked_in_view) =
            remove_the_owner_of_a_shared_tab(cx, Handed::UnsavedElsewhere);
        assert_eq!((shared, asked_in_view), (false, true));
    }
}
