use async_channel::Receiver;
use gpui::{AsyncWindowContext, Context, WeakEntity, Window};
use store::Outcome;

use crate::phone::link::inbox::Inbox;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::swift::said::problem::problem;

impl PhoneView {
    pub fn listen(
        &self,
        inbox: &Inbox,
        window: &Window,
        cx: &Context<'_, Self>,
    ) {
        let (changes, outcomes) = (inbox.changes(), inbox.outcomes());
        cx.spawn_in(window, async move |view, cx| {
            follow_changes(&changes, &view, cx).await;
        })
        .detach();
        cx.spawn_in(window, async move |view, cx| {
            hear_outcomes(&outcomes, &view, cx).await;
        })
        .detach();
    }

    fn hear_outcome(
        &mut self,
        outcome: Outcome,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            Outcome::OpenChat { chat, .. } => self.open_thread(&chat, window, cx),
            Outcome::OpenDraft(draft) | Outcome::ComposeChat(draft) => {
                self.open_thread(&draft.id, window, cx);
            },
            Outcome::AskedFrom { then, .. } => self.hear_outcome(*then, window, cx),
            Outcome::Failed(reason) => self.ports.fail(&reason),
            Outcome::Refused {
                title,
                reason: message,
            }
            | Outcome::Alert { title, message } => {
                self.ports.voice.say(&problem((&title, &message)));
            },
            other => tracing::debug!(?other, "no page of this app answers this yet"),
        }
    }
}

async fn follow_changes(
    changes: &Receiver<()>,
    view: &WeakEntity<PhoneView>,
    cx: &mut AsyncWindowContext,
) {
    while changes.recv().await.is_ok() {
        pass_on(view, PhoneView::follow, cx);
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

fn hearing(outcome: Outcome) -> impl FnOnce(&mut PhoneView, &Window, &mut Context<'_, PhoneView>) {
    move |view, window, cx| view.hear_outcome(outcome, window, cx)
}

fn pass_on(
    view: &WeakEntity<PhoneView>,
    news: impl FnOnce(&mut PhoneView, &Window, &mut Context<'_, PhoneView>),
    cx: &mut AsyncWindowContext,
) {
    let heard = view.update_in(cx, |view, window, cx| news(view, window, cx));
    if heard.is_err() {
        tracing::debug!("the window is gone");
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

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
}
