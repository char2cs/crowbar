use async_channel::Receiver;
use gpui::{AsyncWindowContext, Context, WeakEntity, Window};
use sidebar::RowId;
use store::Outcome;
use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::phone::link::inbox::Inbox;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::problem::problem;

pub(crate) const NOTE: &str = "command";

impl PhoneView {
    pub fn listen(
        &self,
        inbox: &Inbox,
        window: &Window,
        cx: &Context<'_, Self>,
    ) {
        let (changes, outcomes) = (inbox.changes(), inbox.outcomes());
        let links = inbox.links();
        cx.spawn_in(window, async move |view, cx| {
            follow_changes(&changes, &view, cx).await;
        })
        .detach();
        cx.spawn_in(window, async move |view, cx| {
            hear_outcomes(&outcomes, &view, cx).await;
        })
        .detach();
        cx.spawn_in(window, async move |view, cx| {
            hear_links(&links, &view, cx).await;
        })
        .detach();
    }

    pub(crate) fn hear_outcome(
        &mut self,
        outcome: Outcome,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.panels.settings_took(&outcome) {
            return;
        }
        match outcome {
            Outcome::OpenChat { chat, project } => {
                self.open_thread((&project, &chat), window, cx);
            },
            Outcome::OpenDraft(draft) | Outcome::ComposeChat(draft) => {
                self.compose(draft, window, cx);
            },
            Outcome::EnterFolder(folder) => self.enter_folder(&folder, window, cx),
            Outcome::AskedFrom { ref then, .. } if belongs_to_a_thread(then) => {
                self.pass_to_the_work(outcome, cx);
            },
            Outcome::AskedFrom { then, .. } | Outcome::Answered { then, .. } => {
                self.hear_outcome(*then, window, cx);
            },
            Outcome::Failed(reason) => self.ports.fail(&reason),
            Outcome::Refused { title, reason } => self.tell_refusal((title, reason), cx),
            Outcome::Alert { title, message } => {
                self.ports.voice.say(&problem((&title, &message)));
            },
            Outcome::RemovalRefused { row, reason } => self
                .threads
                .update(cx, |threads, cx| threads.removal_refused(&row, reason, cx)),
            Outcome::RowKept(row) => self
                .threads
                .update(cx, |threads, cx| threads.row_kept(&row, cx)),
            Outcome::MoveUnanswered(row) => self
                .threads
                .update(cx, |threads, cx| threads.unanswered(&row, cx)),
            Outcome::AlsoRemoved { titles } => self
                .threads
                .update(cx, |threads, cx| threads.also_removed(&titles, cx)),
            Outcome::Noted(text) => self.show_note(text, cx),
            other => self.hear_for_the_pages(other, cx),
        }
    }

    fn tell_refusal(
        &self,
        words: (String, String),
        cx: &mut Context<'_, Self>,
    ) {
        let (title, reason) = words.clone();
        let is_of_a_drop = self
            .threads
            .update(cx, |threads, cx| threads.turned_down(words, cx));
        if !is_of_a_drop {
            self.ports.voice.say(&problem((&title, &reason)));
        }
    }

    fn hear_for_the_pages(
        &mut self,
        outcome: Outcome,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            Outcome::Footer {
                pane,
                space,
                contributors,
            } => self.offer_places((&pane, &space), &contributors, cx),
            Outcome::NeedsApproval { extension, message } => self.ask_approval(extension, message),
            Outcome::ExtensionsChanged(host) => self.follow_extensions(&host, cx),
            Outcome::Attach {
                pane,
                type_id,
                blob_key,
            } => self.attach_to_the_page((&pane, &type_id, &blob_key), cx),
            Outcome::RevealFolder(row) => self.take_the_move(row, cx),
            other => self.pass_to_the_work(other, cx),
        }
    }

    fn take_the_move(
        &self,
        row: String,
        cx: &mut Context<'_, Self>,
    ) {
        let taken = RowId::from(row.as_str());
        self.threads
            .update(cx, |threads, _| threads.accepted(&taken));
        self.pass_to_the_work(Outcome::RevealFolder(row), cx);
    }

    pub(crate) fn show_note(
        &self,
        text: String,
        cx: &mut Context<'_, Self>,
    ) {
        let note = (
            ToastContent::new(ToastKind::Info, text),
            ToastLifetime::default(),
        );
        self.toasts
            .update(cx, |toasts, cx| toasts.show(NOTE, note, cx));
    }
}

fn belongs_to_a_thread(outcome: &Outcome) -> bool {
    matches!(outcome, Outcome::OpenIdeTab { .. } | Outcome::ShowPanel(_))
}

async fn follow_changes(
    changes: &Receiver<()>,
    view: &WeakEntity<PhoneView>,
    cx: &mut AsyncWindowContext,
) {
    while changes.recv().await.is_ok() {
        pass_on(view, |view, window, cx| view.follow(window, cx), cx);
    }
}

async fn hear_outcomes(
    outcomes: &Receiver<Outcome>,
    view: &WeakEntity<PhoneView>,
    cx: &mut AsyncWindowContext,
) {
    while let Ok(outcome) = outcomes.recv().await {
        pass_on(view, hearing(outcome), cx);
    }
}

async fn hear_links(
    links: &Receiver<String>,
    view: &WeakEntity<PhoneView>,
    cx: &mut AsyncWindowContext,
) {
    while let Ok(link) = links.recv().await {
        pass_on(
            view,
            |view, window, cx| view.follow_link(&link, window, cx),
            cx,
        );
    }
}

fn hearing(
    outcome: Outcome
) -> impl FnOnce(&mut PhoneView, &mut Window, &mut Context<'_, PhoneView>) {
    move |view, window, cx| view.hear_outcome(outcome, window, cx)
}

fn pass_on(
    view: &WeakEntity<PhoneView>,
    news: impl FnOnce(&mut PhoneView, &mut Window, &mut Context<'_, PhoneView>),
    cx: &mut AsyncWindowContext,
) {
    let heard = view.update_in(cx, |view, window, cx| news(view, window, cx));
    if heard.is_err() {
        tracing::debug!("the window is gone");
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Pixels, Point, TestAppContext, px};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    #[gpui::test]
    fn a_drop_the_computer_refuses_is_said_once_the_row_is_back(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.press_part("row inv demo");
        let rows = opened.ids_of("row inv");
        let [onto, .., held] = &rows[..] else {
            panic!("two rows: {rows:?}");
        };
        let from = opened.part(held).center();
        let onto = opened.part(onto).center();
        let carry = |at: Point<Pixels>, phase: &str| {
            format!(
                r#"{{"kind":"carry","row":"{held}","at":{{"x":{},"y":{}}},"phase":"{phase}"}}"#,
                f32::from(at.x),
                f32::from(at.y)
            )
        };
        opened.tell(&carry(from, "began"));
        assert!(opened.ear.asked(&carry(onto, "ended")).is_some());
        opened.send(Outcome::Refused {
            title: "Move".into(),
            reason: "It is still working".into(),
        });
        assert_eq!(
            opened.problem(),
            None,
            "nothing is put up while the picture flies"
        );
        opened.tell(r#"{"kind":"landed"}"#);
        opened.settle();
        let said = ("Move".to_owned(), "It is still working".to_owned());
        assert_eq!(opened.problem(), Some(said));
    }

    #[gpui::test]
    fn after_a_drop_the_computer_took_a_refusal_is_said_at_once(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.press_part("row inv demo");
        let rows = opened.ids_of("row inv");
        let [onto, .., held] = &rows[..] else {
            panic!("two rows: {rows:?}");
        };
        let from = opened.part(held).center();
        let onto = opened.part(onto).center();
        let carry = |at: Point<Pixels>, phase: &str| {
            format!(
                r#"{{"kind":"carry","row":"{held}","at":{{"x":{},"y":{}}},"phase":"{phase}"}}"#,
                f32::from(at.x),
                f32::from(at.y)
            )
        };
        opened.tell(&carry(from, "began"));
        assert!(opened.ear.asked(&carry(onto, "ended")).is_some());
        let row = held.rsplit(' ').next().expect("the row");
        opened.send(Outcome::RevealFolder(row.to_owned()));
        opened.send(Outcome::Refused {
            title: "Delete".into(),
            reason: "It has changes".into(),
        });
        let said = ("Delete".to_owned(), "It has changes".to_owned());
        assert_eq!(opened.problem(), Some(said));
    }

    #[gpui::test]
    fn what_was_lost_on_the_way_is_not_said(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let row = || RowId::from("t");
        for outcome in [Outcome::RowKept(row()), Outcome::MoveUnanswered(row())] {
            opened.send(outcome);
            opened.settle();
            assert_eq!(opened.problem(), None);
        }
    }

    #[gpui::test]
    fn what_goes_wrong_is_said_in_an_alert(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let refused = Outcome::Refused {
            title: "Not now".into(),
            reason: "The host is busy.".into(),
        };
        let alert = Outcome::Alert {
            title: "Sorry".into(),
            message: "No room.".into(),
        };
        for (outcome, want) in [
            (
                Outcome::Failed("No disk.".into()),
                ("That did not work", "No disk."),
            ),
            (refused, ("Not now", "The host is busy.")),
            (alert, ("Sorry", "No room.")),
        ] {
            opened.send(outcome);
            let (title, message) = opened.problem().expect("an alert");
            assert_eq!((title.as_str(), message.as_str()), want);
        }
    }

    #[gpui::test]
    fn a_late_answer_does_not_turn_the_page_of_another_thread(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.hear_outcome("chat");
        opened.settle();
        let before = opened.standing();
        let origin = store::Origin {
            window: store::Follower::MAIN,
            thread: Some("other".to_owned()),
        };
        let then = Outcome::ShowPanel(sidebar::ExtensionPanel::new("git", "changes"));
        let then = Box::new(then);
        opened.send(Outcome::AskedFrom { origin, then });
        opened.settle();
        assert_eq!(opened.standing(), before);
    }

    #[gpui::test]
    fn a_note_is_shown_for_a_moment_and_a_text_is_copied(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let shown = |opened: &Opened| {
            let view = opened
                .ear
                .view
                .read_with(&opened.window, |view, _| view.toasts.clone());
            view.read_with(&opened.window, |toasts, _| !toasts.is_empty())
        };
        opened.send(Outcome::Noted("Moved".into()));
        assert!(shown(&opened));
        opened.settle();
        opened.settle();
        assert!(!shown(&opened));
        opened.send(Outcome::CopyText("feat/link".into()));
        let copied = opened.window.read_from_clipboard();
        assert_eq!(
            copied.and_then(|item| item.text()),
            Some("feat/link".into())
        );
    }

    #[gpui::test]
    fn a_note_stands_between_the_sides(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        for (width, left, right) in [(466.0, 0.0, 84.0), (874.0, 59.0, 59.0)] {
            opened.stand_on((width, 678.0), (left, right));
            opened.send(Outcome::Noted("Moved".into()));
            let area = opened.said_notes().pop().expect("a note").area;
            assert!(area.x >= left, "{area:?}");
            assert!(area.x + area.width <= width - right, "{area:?}");
        }
    }
}
