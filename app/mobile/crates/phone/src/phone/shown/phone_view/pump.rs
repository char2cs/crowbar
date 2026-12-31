use async_channel::Receiver;
use gpui::{AsyncWindowContext, Context, WeakEntity, Window};
use sidebar::{Host, HostId};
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
            Outcome::OpenChat { chat, project } => self.open_made((&project, &chat), window, cx),
            Outcome::OpenDraft(draft) | Outcome::ComposeChat(draft) => {
                self.open_made((&draft.space, &draft.id), window, cx);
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

    fn open_made(
        &mut self,
        (space, thread): (&str, &str),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(host) = self.host_of(space) {
            self.go(|route| route.enter_host(host.as_str()));
        }
        self.go(|route| route.enter_space(space));
        let level = self.route.level();
        self.stage
            .update(cx, |stage, cx| stage.open_level(level, window, cx));
        self.awaited = Some(thread.to_owned());
        self.open_thread(thread, window, cx);
        self.follow(window, cx);
    }

    fn host_of(
        &self,
        space: &str,
    ) -> Option<HostId> {
        let places = &self.ports.places;
        let has_it = |host: &Host| {
            let listed = places.projects_on(&host.id);
            listed.iter().any(|project| project.id.as_str() == space)
        };
        let mut hosts = self.chosen_host().into_iter().chain(places.hosts());
        hosts.find(has_it).map(|host| host.id)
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
    use sidebar::{Command, DemoShell};
    use stage::Page;
    use store::DraftThread;
    use store::footer::Mode;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{open, open_with};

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

    fn made_in(
        space: &str,
        id: &str,
    ) -> [Outcome; 2] {
        let draft = DraftThread {
            id: id.into(),
            space: space.into(),
            folder: String::new(),
            parent: String::new(),
            mode: Mode::New,
        };
        let chat = Outcome::OpenChat {
            chat: id.into(),
            project: space.into(),
        };
        [chat, Outcome::OpenDraft(draft)]
    }

    #[gpui::test]
    fn a_new_thread_opens_in_the_space_and_on_the_host_it_was_made_for(cx: &mut TestAppContext) {
        type Shell = fn() -> DemoShell;
        const CASES: [(Shell, &str); 2] = [
            (DemoShell::rich, "local"),
            (DemoShell::on_down_host, "devbox"),
        ];
        let made = made_in("website", "new").into_iter().enumerate();
        let cases = made.flat_map(|(at, outcome)| CASES.map(|case| (at, outcome.clone(), case)));
        for (at, outcome, (shell, host)) in cases {
            let mut route = Route::default();
            route.enter_host("local");
            route.enter_space("inv");
            let mut opened = open_with(cx, (route, px(402.0)), shell());
            opened.send(outcome);
            let route = opened.route();
            let found = (route.host(), route.space(), route.thread());
            assert_eq!(found, (Some(host), Some("website"), Some("new")), "{at}");
            assert!(opened.asked(&Command::SelectProject("website".into())));
            assert_eq!(opened.standing().0, Page::Thread);
        }
    }
}
