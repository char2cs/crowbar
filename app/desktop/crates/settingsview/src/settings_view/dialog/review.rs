use gpui::{Context, Window};
use settings::{EXTENSION_RECORDS, Effect, RecordCommand, Review};

use crate::interaction::ShownReview;
use crate::settings_view::SettingsView;

fn confirmed(
    seen: &Review,
    extension: &str,
) -> Effect {
    Effect::Record {
        source: EXTENSION_RECORDS.to_owned(),
        record: extension.to_owned(),
        command: RecordCommand::Agreed {
            purpose: seen.purpose,
            reviewed: seen.reviewed.clone(),
        },
    }
}

impl SettingsView {
    pub(in crate::settings_view) fn review_shown(&self) -> Option<&ShownReview> {
        self.dialog.as_ref().map(|opened| &opened.shown)
    }

    pub(in crate::settings_view) fn accept_review(
        &mut self,
        seen: &Review,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Effect> {
        let extension = self.dialog.as_ref()?.extension.as_str();
        if self.records.review(extension, seen.purpose).as_ref() != Some(seen) {
            return None;
        }
        let go = confirmed(seen, extension);
        self.answered.clone_from(&self.dialog);
        self.close_dialog(window, cx);
        Some(go)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        Keystroke, Modifiers, MouseButton, TestAppContext, VisualTestContext, point, px, size,
    };
    use settings::{
        Change, EXTENSION_RECORDS, ExtensionSection, PageId, Record, RecordAction, RecordCommand,
        RecordFlag, Review, ReviewAdd, ReviewAsk, ReviewPurpose, ReviewTool,
    };
    use ui::{Theme, ThemeMode};

    use crate::interaction::Intent;
    use crate::screen::pages::records::test_support::{extension_backend, open_backed};
    use crate::test_support::{Harness, run};

    fn turn_on() -> Review {
        Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Workflows".to_owned(),
            description: String::new(),
            version: "0.9.0".to_owned(),
            author: "Ada".to_owned(),
            host: Some("build-box".to_owned()),
            adds: vec![added("Tabs", &["Board", "Task"])],
            asks: vec![asked("Run git")],
            tools: vec![run_one()],
            commands: Vec::new(),
            reviewed: "d1".to_owned(),
            refused_answer: None,
        }
    }

    fn added(
        kind: &'static str,
        names: &[&str],
    ) -> ReviewAdd {
        ReviewAdd {
            kind,
            names: names.iter().map(|name| (*name).to_owned()).collect(),
        }
    }

    fn run_one() -> ReviewTool {
        ReviewTool {
            name: "run".to_owned(),
            description: "Run one".to_owned(),
        }
    }

    fn asked(label: &str) -> ReviewAsk {
        ReviewAsk {
            label: label.to_owned(),
            sentence: format!("Workflows wants to: {label}."),
        }
    }

    fn update() -> Review {
        Review {
            purpose: ReviewPurpose::Update,
            version: "1.3.0".to_owned(),
            commands: vec!["git clean -fd".to_owned()],
            ..turn_on()
        }
    }

    fn huge() -> Review {
        let asks = (0..60).map(|at| asked(&format!("Run {at}")));
        Review {
            asks: asks.collect(),
            ..turn_on()
        }
    }

    fn listed<'a>(
        cx: &'a mut TestAppContext,
        (page, review): (&str, Review),
    ) -> (Harness, &'a mut VisualTestContext) {
        let notices = ExtensionSection::Notices.source("dw");
        let asking = Record::new("dw", "Workflows").action(RecordAction::text("review", "Review"));
        let lists = vec![
            (EXTENSION_RECORDS, vec![asking.clone()]),
            (notices.as_str(), vec![asking]),
        ];
        let backend = extension_backend(lists).with_review("dw", review);
        open_backed(cx, page, (backend, None))
    }

    fn press(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) {
        let button = cx.debug_bounds(selector).unwrap();
        cx.simulate_click(button.center(), Modifiers::none());
        cx.run_until_parked();
    }

    fn shown(cx: &mut VisualTestContext) -> bool {
        cx.run_until_parked();
        cx.debug_bounds("review-list").is_some()
    }

    fn opened(
        cx: &mut TestAppContext,
        review: Review,
    ) -> (Harness, &mut VisualTestContext) {
        let (harness, cx, opener) = match review.purpose {
            ReviewPurpose::TurnOn => {
                let (harness, cx) = switchable(cx, ("extensions", off()), review);
                (harness, cx, "flag-dw-enabled")
            },
            ReviewPurpose::Update => {
                let (harness, cx) = listed(cx, ("extensions", review));
                (harness, cx, "record-action-dw-review")
            },
        };
        assert!(!shown(cx), "closed until asked for");
        press(cx, opener);
        assert!(shown(cx), "opened");
        (harness, cx)
    }

    fn sent(harness: &Harness) -> Vec<RecordCommand> {
        let commands = harness.backend.commands().into_iter();
        commands
            .map(|(source, record, command)| {
                assert_eq!(
                    (source.as_str(), record.as_str()),
                    (EXTENSION_RECORDS, "dw")
                );
                command
            })
            .collect()
    }

    fn agreed(
        purpose: ReviewPurpose,
        reviewed: &str,
    ) -> RecordCommand {
        RecordCommand::Agreed {
            purpose,
            reviewed: reviewed.to_owned(),
        }
    }

    fn enable() -> RecordCommand {
        agreed(ReviewPurpose::TurnOn, "d1")
    }

    fn disable() -> RecordCommand {
        RecordCommand::SetFlag {
            flag: "enabled".to_owned(),
            on: false,
        }
    }

    fn accept() -> RecordCommand {
        agreed(ReviewPurpose::Update, "d1")
    }

    fn off() -> RecordFlag {
        RecordFlag::new("enabled", "Enabled")
    }

    fn switchable<'a>(
        cx: &'a mut TestAppContext,
        (page, flag): (&str, RecordFlag),
        review: Review,
    ) -> (Harness, &'a mut VisualTestContext) {
        let record = Record::new("dw", "Workflows").flag(flag);
        let backend =
            extension_backend(vec![(EXTENSION_RECORDS, vec![record])]).with_review("dw", review);
        open_backed(cx, page, (backend, None))
    }

    fn switch_on_and_answer(
        cx: &mut TestAppContext,
        page: &str,
        (button, commands): (&'static str, Vec<RecordCommand>),
    ) {
        let (harness, cx) = switchable(cx, (page, off()), turn_on());
        press(cx, "flag-dw-enabled");
        assert!(shown(cx), "{page}: asked");
        assert_eq!(sent(&harness), [], "{page}: nothing is switched yet");
        press(cx, button);
        assert!(!shown(cx), "{page}: {button}");
        assert_eq!(sent(&harness), commands, "{page}: {button}");
    }

    #[gpui::test]
    fn switching_on_asks_first_and_only_turn_on_switches_it_on(cx: &mut TestAppContext) {
        for page in ["extensions", "extension-dw"] {
            switch_on_and_answer(cx, page, ("review-not-now", Vec::new()));
            switch_on_and_answer(cx, page, ("review-go", vec![enable()]));
        }
    }

    fn drawn_whole(
        cx: &mut TestAppContext,
        mode: ThemeMode,
    ) {
        const PARTS: [&str; 5] = [
            "review-section-Asks for",
            "review-item-Run git",
            "review-section-Adds",
            "review-not-now",
            "review-go",
        ];
        let (_harness, cx) = switchable(cx, ("extensions", off()), turn_on());
        cx.update(|_, cx| Theme::app(cx).with_mode(mode).install(cx));
        press(cx, "flag-dw-enabled");
        for part in PARTS {
            let bounds = cx.debug_bounds(part).expect(part);
            assert!(bounds.size.height > px(0.0), "{mode:?} {part}");
        }
    }

    #[gpui::test]
    fn every_part_of_it_is_drawn_in_light_and_in_dark(cx: &mut TestAppContext) {
        for mode in [ThemeMode::Light, ThemeMode::Dark] {
            drawn_whole(cx, mode);
        }
    }

    #[gpui::test]
    fn switching_off_asks_nothing(cx: &mut TestAppContext) {
        for page in ["extensions", "extension-dw"] {
            let (harness, cx) = switchable(cx, (page, off().on()), turn_on());
            press(cx, "flag-dw-enabled");
            assert!(!shown(cx), "{page}");
            assert_eq!(sent(&harness), [disable()], "{page}");
        }
    }

    #[gpui::test]
    fn the_list_and_the_page_both_open_an_update_and_its_button_accepts_it(
        cx: &mut TestAppContext
    ) {
        for page in ["extensions", "extension-dw"] {
            let (harness, cx) = listed(cx, (page, update()));
            press(cx, "record-action-dw-review");
            assert_eq!(sent(&harness), [], "{page}: opening it changes nothing");
            press(cx, "review-go");
            assert_eq!(sent(&harness), [accept()], "{page}");
            assert!(!shown(cx), "{page}");
        }
    }

    #[gpui::test]
    fn what_it_may_do_stands_first_and_what_it_adds_last_with_one_entry_for_each_kind(
        cx: &mut TestAppContext
    ) {
        let actions = added("Actions", &["Detach", "Retry", "Lock"]);
        let review = Review {
            adds: vec![actions, added("Settings", &["Badges"])],
            ..update()
        };
        let (_harness, cx) = opened(cx, review);
        let order = [
            "review-section-Asks for",
            "review-item-Run git",
            "review-section-Commands",
            "review-section-Agent tools",
            "review-section-Adds",
            "review-item-Actions",
            "review-item-Settings",
        ];
        let tops = order.map(|name| cx.debug_bounds(name).expect(name).top());
        assert!(tops.is_sorted(), "{tops:?}");
        let list = cx.debug_bounds("review-list").unwrap();
        let first = cx.debug_bounds("review-item-Run git").unwrap();
        assert!(first.bottom() < list.bottom(), "seen without scrolling");
        let heights = ["review-item-Actions", "review-item-Settings"]
            .map(|name| cx.debug_bounds(name).unwrap().size.height);
        assert_eq!(heights[0], heights[1], "three names take one line");
    }

    type Close = fn(&Harness, &mut VisualTestContext);

    const CLOSES: [(&str, Close); 7] = [
        ("escape", |_, cx| cx.simulate_keystrokes("escape")),
        ("the scrim", |_, cx| {
            cx.simulate_click(point(px(2.0), px(2.0)), Modifiers::none());
        }),
        ("not now", |_, cx| press(cx, "review-not-now")),
        ("the extension is gone", |harness, _| {
            harness.backend.uninstall("dw");
        }),
        ("another host", |harness, cx| {
            run(harness, Intent::ChooseEngineHost("local".to_owned()), cx);
        }),
        ("another page", |harness, cx| {
            let general = PageId::from("general");
            harness
                .view
                .update(cx, |view, cx| view.show_page(&general, cx));
        }),
        ("return on opening", |_, cx| {
            enter(cx);
            assert!(shown(cx), "Return neither accepts nor closes");
            cx.simulate_keystrokes("escape");
        }),
    ];

    #[gpui::test]
    fn every_other_way_out_means_not_now_and_uncovers_the_webviews(cx: &mut TestAppContext) {
        for (name, close) in CLOSES {
            let (harness, cx) = opened(cx, turn_on());
            assert!(ui::testing::covered(cx).0, "{name}: webviews are covered");
            close(&harness, cx);
            assert!(!shown(cx), "{name}");
            assert!(!ui::testing::covered(cx).0, "{name}: webviews are back");
            assert_eq!(sent(&harness), [], "{name}: nothing is granted");
        }
    }

    fn enter(cx: &mut VisualTestContext) {
        cx.simulate_keystrokes("enter");
        let keystroke = Keystroke::parse("enter").unwrap();
        cx.simulate_event(gpui::KeyUpEvent { keystroke });
        cx.run_until_parked();
    }

    #[gpui::test]
    fn return_accepts_only_from_the_button_that_does(cx: &mut TestAppContext) {
        for (tabs, granted) in [("tab", vec![]), ("tab tab", vec![enable()])] {
            let (harness, cx) = opened(cx, turn_on());
            cx.simulate_keystrokes(tabs);
            enter(cx);
            assert_eq!(sent(&harness), granted, "after {tabs}");
            assert!(!shown(cx), "after {tabs}: it was answered");
        }
    }

    fn wants_more() -> Review {
        Review {
            asks: vec![asked("Run git"), asked("Run rm")],
            ..turn_on()
        }
    }

    #[gpui::test]
    fn what_changed_unseen_is_not_accepted_but_shown_and_then_can_be(cx: &mut TestAppContext) {
        let (harness, cx) = opened(cx, turn_on());
        assert!(cx.debug_bounds("review-item-Run rm").is_none());
        drop(harness.backend.clone().with_review("dw", wants_more()));
        press(cx, "review-go");
        assert_eq!(sent(&harness), [], "it asks for more than was shown");
        assert!(shown(cx), "it stays open");
        assert!(cx.debug_bounds("review-item-Run rm").is_some());
        assert!(cx.debug_bounds("review-changed").is_some());
        press(cx, "review-go");
        assert_eq!(sent(&harness), [enable()], "now it was shown");
    }

    #[gpui::test]
    fn a_change_heard_while_it_is_open_is_drawn_and_what_is_drawn_is_accepted(
        cx: &mut TestAppContext
    ) {
        let (harness, cx) = opened(cx, turn_on());
        let backend = harness.backend.clone().with_review("dw", wants_more());
        backend.notify(&Change::Records(EXTENSION_RECORDS.to_owned()));
        assert!(shown(cx));
        assert!(cx.debug_bounds("review-item-Run rm").is_some());
        assert!(cx.debug_bounds("review-changed").is_some());
        press(cx, "review-go");
        assert_eq!(sent(&harness), [enable()]);
    }

    fn refused_as_outdated(answer: &str) -> Review {
        Review {
            reviewed: "d2".to_owned(),
            refused_answer: Some(answer.to_owned()),
            ..wants_more()
        }
    }

    fn heard(
        harness: &Harness,
        cx: &mut VisualTestContext,
        review: Review,
    ) {
        let backend = harness.backend.clone().with_review("dw", review);
        backend.notify(&Change::Records(EXTENSION_RECORDS.to_owned()));
        cx.run_until_parked();
    }

    #[gpui::test]
    fn an_answer_refused_as_outdated_shows_the_new_list_and_says_it_changed(
        cx: &mut TestAppContext
    ) {
        let (harness, cx) = opened(cx, turn_on());
        press(cx, "review-go");
        assert!(!shown(cx), "answered");
        heard(&harness, cx, refused_as_outdated("d1"));
        assert!(shown(cx), "asked again");
        assert!(cx.debug_bounds("review-item-Run rm").is_some());
        assert!(cx.debug_bounds("review-changed").is_some());
        press(cx, "review-go");
        assert_eq!(
            sent(&harness),
            [enable(), agreed(ReviewPurpose::TurnOn, "d2")]
        );
        heard(&harness, cx, refused_as_outdated("d1"));
        assert!(!shown(cx), "the earlier refusal does not ask a third time");
    }

    #[gpui::test]
    fn a_change_that_refused_nothing_does_not_bring_the_dialog_back(cx: &mut TestAppContext) {
        let (harness, cx) = opened(cx, turn_on());
        press(cx, "review-go");
        heard(&harness, cx, wants_more());
        assert!(!shown(cx));
    }

    fn swapped() -> Review {
        Review {
            asks: vec![asked("Run rm")],
            ..turn_on()
        }
    }

    fn swap(harness: &Harness) {
        let backend = harness.backend.clone().with_review("dw", swapped());
        backend.notify(&Change::Records(EXTENSION_RECORDS.to_owned()));
    }

    #[gpui::test]
    fn a_press_begun_on_the_old_content_does_not_end_on_the_new(cx: &mut TestAppContext) {
        let (harness, cx) = opened(cx, turn_on());
        swap(&harness);
        assert!(shown(cx));
        let settled = cx.debug_bounds("review-go").unwrap().center();
        let backend = harness.backend.clone().with_review("dw", turn_on());
        cx.simulate_mouse_down(settled, MouseButton::Left, Modifiers::none());
        backend.notify(&Change::Records(EXTENSION_RECORDS.to_owned()));
        cx.run_until_parked();
        assert!(cx.debug_bounds("review-go").unwrap().contains(&settled));
        cx.simulate_mouse_up(settled, MouseButton::Left, Modifiers::none());
        cx.run_until_parked();
        assert_eq!(sent(&harness), [], "released over a new question");
        assert!(shown(cx));
        press(cx, "review-go");
        assert_eq!(sent(&harness), [enable()], "a whole press answers it");
    }

    #[gpui::test]
    fn a_change_takes_return_away_from_the_button_that_accepts(cx: &mut TestAppContext) {
        let (harness, cx) = opened(cx, turn_on());
        cx.simulate_keystrokes("tab tab");
        swap(&harness);
        assert!(shown(cx));
        enter(cx);
        assert_eq!(sent(&harness), [], "it was focused for the old content");
        assert!(shown(cx));
        cx.simulate_keystrokes("tab tab");
        enter(cx);
        assert_eq!(sent(&harness), [enable()]);
    }

    #[gpui::test]
    fn a_long_review_scrolls_with_its_buttons_in_reach_in_a_short_window(cx: &mut TestAppContext) {
        let (harness, cx) = opened(cx, huge());
        for height in [1080.0, 600.0, 320.0] {
            cx.simulate_resize(size(px(700.0), px(height)));
            cx.run_until_parked();
            let list = cx.debug_bounds("review-list").unwrap();
            let go = cx.debug_bounds("review-go").unwrap();
            assert!(list.size.height > px(40.0), "{height}: {list:?}");
            assert!(list.bottom() <= go.top(), "{height}: {list:?} {go:?}");
            assert!(go.bottom() <= px(height), "{height}: {go:?}");
        }
        let list = cx.debug_bounds("review-list").unwrap();
        let before = cx.debug_bounds("review-section-Asks for").unwrap().top();
        cx.simulate_event(gpui::ScrollEvent {
            position: list.center(),
            delta: gpui::ScrollDelta::Pixels(point(px(0.0), px(-200.0))),
            ..Default::default()
        });
        cx.run_until_parked();
        let after = cx.debug_bounds("review-section-Asks for").unwrap().top();
        assert_eq!(before - after, px(200.0));
        press(cx, "review-go");
        assert_eq!(sent(&harness), [enable()], "its button works there");
    }
}
