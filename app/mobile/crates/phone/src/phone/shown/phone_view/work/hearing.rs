use codeview::Event;
use gpui::{Context, Subscription, Window};
use pagefeed::setting_of;
use panehost::HostEvent;
use protocol::SettingKey;
use serde_json::Value;
use settings::Key;
use stage::Page;
use store::Outcome;

use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::Work;

const DISMISS: &str = "newThread.dismiss";
const SHOW_THE_CODE: &str = "panes.toggleEditor";

impl PhoneView {
    pub(crate) fn listen_to(
        work: &Work,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Subscription {
        cx.subscribe_in(&work.desk, window, |view, _, event, window, cx| {
            view.hear_the_work(event, window, cx);
        })
    }

    pub(crate) fn hear_the_work(
        &mut self,
        event: &Event,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let is_pressed =
            matches!(event, Event::Page(told) if matches!(**told, HostEvent::PageFocused { .. }));
        if is_pressed {
            return window.blur(cx);
        }
        match event {
            Event::Turn(page) => self.turn_to(*page, window, cx),
            Event::Ask(request) => self.ports.voice.say(request),
            Event::OpenLink(link) => cx.open_url(link),
            Event::OpenThread(thread) => self.open_an_asked_thread(thread, window, cx),
            Event::PageCall(asked) => {
                let space = self.route.thread().map(|thread| thread.space.as_str());
                let asked = (**asked).clone();
                self.ports.pages.call(space.unwrap_or_default(), asked);
            },
            Event::Page(told) if self.is_of_the_dialog(told, cx) => {
                self.hear_the_dialog(told, window, cx);
            },
            Event::Page(told) => self.hear_a_page(told, cx),
            Event::Command { command, .. } if command == SHOW_THE_CODE => {
                self.turn_to(Page::Code, window, cx);
            },
            Event::Command { command, .. } if self.open_settings_of(command) => {},
            Event::Command { command, .. } if command == DISMISS => {
                self.leave_the_thread(window, cx);
            },
            Event::Became(thread) => self.follow_the_first_message(thread, cx),
            Event::Act { pane, action } => self.act_for(pane, action),
            Event::Changed => {
                self.keep_the_tabs(cx);
                self.follow_what_is_shown(cx);
            },
            Event::Shown => self.follow_what_is_shown(cx),
            Event::Command { .. } => tell_unanswered(event),
        }
    }

    fn follow_what_is_shown(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.follow_places(cx);
        self.name_the_shown_file(cx);
        self.say_the_wishes_in_sight(cx);
    }

    pub(crate) fn pass_to_the_work(
        &self,
        outcome: Outcome,
        cx: &mut Context<'_, Self>,
    ) {
        self.work.desk.update(cx, |desk, cx| desk.hear(outcome, cx));
    }

    pub(super) fn turn_to(
        &self,
        page: Page,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.stage
            .update(cx, |stage, cx| stage.open(page, window, cx));
    }

    fn hear_a_page(
        &mut self,
        told: &HostEvent,
        cx: &mut Context<'_, Self>,
    ) {
        match told {
            HostEvent::Mounted { pane } => {
                self.forget_wishes(|asked| asked != pane);
                self.feed_a_new_page(cx);
                self.ports.composing.send_places_again(pane.as_str());
                cx.notify();
            },
            HostEvent::NewThreadFooterRetried { pane } => {
                self.ports.composing.ask_places_again(pane.as_str());
            },
            HostEvent::SettingRequested { key, value, .. } => self.keep_setting(key, value),
            other => self.hear_a_wish(other, cx),
        }
    }

    fn hear_a_wish(
        &mut self,
        told: &HostEvent,
        cx: &Context<'_, Self>,
    ) {
        match told {
            HostEvent::WishMade { pane, id, wish } => self.grant((pane, *id), wish, cx),
            HostEvent::WishChanged { pane, id, wish } => self.change_wish((pane, *id), wish),
            HostEvent::WishDropped { pane, id } => self.drop_wish((pane, *id)),
            other => tell_unanswered(other),
        }
    }

    fn keep_setting(
        &self,
        key: &SettingKey,
        value: &Value,
    ) {
        let Some(value) = setting_of(value) else {
            return tell_unkept(key, &"no setting can hold it");
        };
        let settings = &self.ports.settings.settings;
        let kept = settings.set(&Key::new(key.as_str()), value);
        kept.unwrap_or_else(|error| tell_unkept(key, &error));
    }
}

fn tell_unkept(
    key: &SettingKey,
    why: &dyn std::fmt::Display,
) {
    tracing::warn!(%key, %why, "what a page chose was not kept");
}

fn tell_unanswered(told: &impl std::fmt::Debug) {
    tracing::debug!(?told, "no page of this app answers this yet");
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn what_a_page_asks_for_goes_to_its_owner(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
        opened.page_says(
            r#"{"sdk":1,"kind":"slot.action","extensionId":"git","action":"git.retry","params":{}}"#,
        );
        let acted = [("chat".to_owned(), "git.retry".to_owned())];
        assert_eq!(*opened.web.acted.borrow(), acted);
        opened.page_says(
            r#"{"sdk":1,"kind":"settings.set","version":1,"key":"browserSearchEngine","value":"duck"}"#,
        );
        let kept = opened.setting("browserSearchEngine");
        assert_eq!(kept.as_deref(), Some("duck"));
        opened.page_says(r#"{"sdk":1,"kind":"command.run","command":"panes.toggleEditor"}"#);
        assert_eq!(opened.standing().0, Page::Code);
    }
}
