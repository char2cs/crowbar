use gpui::{Context, TaskExt as _, Window};
use settings::{EXTENSION_RECORDS, Effect, Prompt, RecordCommand, Review, ReviewPurpose};
use ui::{AlertButton, AlertRequest, AlertRole, NativeAlert};

use crate::interaction::Intent;
use crate::interaction::Runner as _;
use crate::settings_view::SettingsView;
use crate::settings_view::review::ReviewAnswer;

fn prompt_request(prompt: &Prompt) -> AlertRequest {
    let go = AlertButton::new(prompt.confirm().action().to_owned(), AlertRole::Destructive);
    AlertRequest::confirm(
        prompt.title().to_owned(),
        prompt.message().to_owned(),
        "Cancel",
        go,
    )
}

const NOT_NOW: &str = "Not now";
const TURN_ON: &str = "Turn on";
const UPDATE: &str = "Update";
const ENABLED_FLAG: &str = "enabled";
const ACCEPT_ACTION: &str = "accept";
const UNKNOWN_AUTHOR: &str = "unknown author";

fn review_request(review: &Review) -> AlertRequest {
    let (title, go) = match review.purpose {
        ReviewPurpose::TurnOn => (format!("Turn on {}?", review.name), TURN_ON),
        ReviewPurpose::Update => (
            format!("Update {} to {}?", review.name, review.version),
            UPDATE,
        ),
    };
    let go = AlertButton::new(go, AlertRole::Accept);
    AlertRequest::confirm(title, review_message(review), NOT_NOW, go)
}

fn review_message(review: &Review) -> String {
    let author = Some(review.author.as_str())
        .filter(|author| !author.is_empty())
        .unwrap_or(UNKNOWN_AUTHOR);
    let identity = [Some(format!("{} · {author}", review.version))]
        .into_iter()
        .chain(review.host.iter().map(|host| Some(format!("On {host}"))))
        .flatten()
        .collect::<Vec<_>>()
        .join("\n");
    let adds: Vec<String> = review.adds.iter().map(|add| format!("• {add}")).collect();
    let asks: Vec<String> = review
        .asks
        .iter()
        .map(|ask| format!("• {}: {}", ask.label, ask.sentence))
        .collect();
    let commands: Vec<String> = review
        .commands
        .iter()
        .map(|command| format!("• {command}"))
        .collect();
    let tools: Vec<String> = review
        .tools
        .iter()
        .map(|tool| format!("• {}: {}", tool.name, tool.description))
        .collect();
    let sections = [
        section("Adds", &adds),
        section("Asks for", &asks),
        section("Commands", &commands),
        section("Agent tools", &tools),
    ];
    std::iter::once(identity)
        .chain(sections.into_iter().flatten())
        .collect::<Vec<_>>()
        .join("\n\n")
}

fn confirmed(
    purpose: ReviewPurpose,
    extension: &str,
) -> Effect {
    let command = match purpose {
        ReviewPurpose::TurnOn => RecordCommand::SetFlag {
            flag: ENABLED_FLAG.to_owned(),
            on: true,
        },
        ReviewPurpose::Update => RecordCommand::Run {
            action: ACCEPT_ACTION.to_owned(),
        },
    };
    Effect::Record {
        source: EXTENSION_RECORDS.to_owned(),
        record: extension.to_owned(),
        command,
    }
}

fn section(
    heading: &str,
    lines: &[String],
) -> Option<String> {
    (!lines.is_empty()).then(|| format!("{heading}\n{}", lines.join("\n")))
}

impl SettingsView {
    pub(crate) fn ask_review(
        &mut self,
        extension: &str,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.reviewing {
            return;
        }
        let Some(review) = self.records.review(extension) else {
            self.notice = Some(format!("{extension} can no longer be reviewed."));
            return;
        };
        self.reviewing = true;
        cx.notify();
        let go = confirmed(review.purpose, extension);
        let answer = NativeAlert::ask(review_request(&review), window, cx);
        cx.spawn_in(window, async move |this, cx| {
            let answer = ReviewAnswer::of(answer.await);
            this.update(cx, |this, cx| this.review_answered(go, answer, cx))
        })
        .detach_and_log_err(cx);
    }

    fn review_answered(
        &mut self,
        go: Effect,
        answer: ReviewAnswer,
        cx: &mut Context<'_, Self>,
    ) {
        self.reviewing = false;
        if answer == ReviewAnswer::Go {
            self.perform(Some(go));
        }
        self.sync_webview();
        cx.notify();
    }

    pub(crate) fn ask_natively(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(prompt) = self.state.prompt() else {
            return;
        };
        let answer = NativeAlert::ask(prompt_request(prompt), window, cx);
        cx.spawn_in(window, async move |this, cx| {
            let intent = match answer.await {
                Some(AlertRequest::GO) => Intent::Accept,
                _ => Intent::Dismiss,
            };
            this.update_in(cx, |this, window, cx| this.run(intent, window, cx))
        })
        .detach_and_log_err(cx);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::TestAppContext;
    use settings::{
        Control, EXTENSION_RECORDS, RecordAction, RecordCommand, Review, ReviewAsk, ReviewPurpose,
        ReviewTool,
    };

    use crate::interaction::Intent;
    use crate::test_support::{backend, inspect, open, open_with, row, run};

    fn clear_data() -> settings::ButtonSpec {
        let clear = row("browserClearData");
        let Control::Button(spec) = clear.control() else {
            panic!("browserClearData is a button row");
        };
        spec.clone()
    }

    #[gpui::test]
    fn without_a_native_dialog_the_question_is_cancelled_and_nothing_runs(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "browser");
        run(&harness, Intent::Button(clear_data()), cx);
        cx.run_until_parked();
        assert_eq!(harness.backend.invoked().len(), 0, "nothing ran");
        assert!(inspect(&harness, cx, |view| view.state.prompt().is_none()));
    }

    #[gpui::test]
    fn with_a_native_dialog_the_question_is_asked_there_and_its_accept_runs_it(
        cx: &mut TestAppContext
    ) {
        let asked: Rc<RefCell<Vec<ui::AlertRequest>>> = Rc::default();
        let heard = Rc::clone(&asked);
        let ask: ui::AskAlert = Rc::new(move |request, _, _| {
            heard.borrow_mut().push(request);
            gpui::Task::ready(Some(1))
        });
        cx.update(|cx| cx.set_global(ui::NativeAlert::new(ask)));
        let (harness, cx) = open(cx, "browser");
        run(&harness, Intent::Button(clear_data()), cx);
        cx.run_until_parked();
        let labels: Vec<Vec<String>> = asked
            .borrow()
            .iter()
            .map(|request| {
                request
                    .buttons
                    .iter()
                    .map(|b| b.label.to_string())
                    .collect()
            })
            .collect();
        assert_eq!(labels.len(), 1, "asked once");
        assert_eq!(labels[0].first().map(String::as_str), Some("Cancel"));
        assert_eq!(harness.backend.invoked().len(), 1, "the accept ran it");
        assert!(inspect(&harness, cx, |view| view.state.prompt().is_none()));
    }

    fn ask() -> ReviewAsk {
        ReviewAsk {
            label: "run git".to_owned(),
            sentence: "Workflows wants to run git on build-box.".to_owned(),
        }
    }

    fn tool() -> ReviewTool {
        ReviewTool {
            name: "run".to_owned(),
            description: "Run one".to_owned(),
        }
    }

    fn workflows() -> Review {
        Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Workflows".to_owned(),
            version: "0.9.0".to_owned(),
            author: "Ada".to_owned(),
            host: Some("build-box".to_owned()),
            adds: vec!["A Workflows tab".to_owned()],
            asks: vec![ask()],
            tools: vec![tool()],
            commands: Vec::new(),
        }
    }

    fn review_intent() -> Intent {
        Intent::RunRecord {
            source: EXTENSION_RECORDS.to_owned(),
            record: "dw".to_owned(),
            action: RecordAction::new("review", "eye", "Review"),
        }
    }

    fn answering(
        cx: &mut TestAppContext,
        pressed: Option<usize>,
    ) -> Rc<RefCell<Vec<ui::AlertRequest>>> {
        let asked: Rc<RefCell<Vec<ui::AlertRequest>>> = Rc::default();
        let heard = Rc::clone(&asked);
        let ask: ui::AskAlert = Rc::new(move |request, _, _| {
            heard.borrow_mut().push(request);
            gpui::Task::ready(pressed)
        });
        cx.update(|cx| cx.set_global(ui::NativeAlert::new(ask)));
        asked
    }

    #[gpui::test]
    fn review_asks_with_what_the_extension_declares_and_turn_on_enables_it(
        cx: &mut TestAppContext
    ) {
        let asked = answering(cx, Some(1));
        let (harness, cx) = open_with(cx, "browser", backend().with_review("dw", workflows()));
        run(&harness, review_intent(), cx);
        let request = asked.borrow().first().cloned().unwrap();
        let buttons: Vec<String> = request
            .buttons
            .iter()
            .map(|b| b.label.to_string())
            .collect();
        assert_eq!(request.title.as_deref(), Some("Turn on Workflows?"));
        assert_eq!(buttons, ["Not now", "Turn on"]);
        assert_eq!(
            request.message.as_ref(),
            "0.9.0 · Ada\nOn build-box\n\nAdds\n• A Workflows tab\n\nAsks for\n• run git: Workflows wants to run git on build-box.\n\nAgent tools\n• run: Run one"
        );
        let enable = RecordCommand::SetFlag {
            flag: "enabled".to_owned(),
            on: true,
        };
        let sent = (EXTENSION_RECORDS.to_owned(), "dw".to_owned(), enable);
        assert_eq!(harness.backend.commands(), [sent]);
        assert!(!inspect(&harness, cx, |view| view.reviewing));
    }

    fn update() -> Review {
        Review {
            purpose: ReviewPurpose::Update,
            version: "1.3.0".to_owned(),
            host: None,
            commands: vec!["git clean -fd".to_owned()],
            ..workflows()
        }
    }

    #[gpui::test]
    fn an_update_review_lists_what_is_new_and_update_accepts_it_once(cx: &mut TestAppContext) {
        let asked = answering(cx, Some(1));
        let (harness, cx) = open_with(cx, "browser", backend().with_review("dw", update()));
        run(&harness, review_intent(), cx);
        let request = asked.borrow().first().cloned().unwrap();
        let buttons: Vec<String> = request
            .buttons
            .iter()
            .map(|b| b.label.to_string())
            .collect();
        assert_eq!(request.title.as_deref(), Some("Update Workflows to 1.3.0?"));
        assert_eq!(buttons, ["Not now", "Update"]);
        assert_eq!(
            request.message.as_ref(),
            "1.3.0 · Ada\n\nAdds\n• A Workflows tab\n\nAsks for\n• run git: Workflows wants to run git on build-box.\n\nCommands\n• git clean -fd\n\nAgent tools\n• run: Run one"
        );
        let accept = RecordCommand::Run {
            action: "accept".to_owned(),
        };
        let sent = (EXTENSION_RECORDS.to_owned(), "dw".to_owned(), accept);
        assert_eq!(harness.backend.commands(), [sent]);
    }

    #[gpui::test]
    fn an_update_answered_not_now_sends_nothing(cx: &mut TestAppContext) {
        let asked = answering(cx, Some(0));
        let (harness, cx) = open_with(cx, "browser", backend().with_review("dw", update()));
        run(&harness, review_intent(), cx);
        assert_eq!(asked.borrow().len(), 1);
        assert_eq!(harness.backend.commands(), []);
    }

    #[gpui::test]
    fn not_now_leaves_the_extension_alone_and_a_missing_one_says_so(cx: &mut TestAppContext) {
        let asked = answering(cx, None);
        let (harness, cx) = open_with(cx, "browser", backend().with_review("dw", workflows()));
        run(&harness, review_intent(), cx);
        assert_eq!(asked.borrow().len(), 1);
        assert_eq!(harness.backend.commands(), []);
        let gone = Intent::RunRecord {
            source: EXTENSION_RECORDS.to_owned(),
            record: "gone".to_owned(),
            action: RecordAction::new("review", "eye", "Review"),
        };
        run(&harness, gone, cx);
        assert_eq!(asked.borrow().len(), 1, "nothing to ask about");
        assert!(inspect(&harness, cx, |view| view.notice.is_some()));
    }

    #[gpui::test]
    fn every_webview_is_covered_while_the_review_is_open(cx: &mut TestAppContext) {
        let ask: ui::AskAlert = Rc::new(|_, _, cx| {
            cx.spawn(async move |_| std::future::pending::<Option<usize>>().await)
        });
        cx.update(|cx| cx.set_global(ui::NativeAlert::new(ask)));
        let (harness, cx) = open_with(cx, "browser", backend().with_review("dw", workflows()));
        assert!(!ui::testing::covered(cx).0);
        run(&harness, review_intent(), cx);
        assert!(inspect(&harness, cx, |view| view.reviewing));
        assert!(ui::testing::covered(cx).0);
    }
}
