use std::sync::mpsc::Sender;

use gpui::{AnyWindowHandle, App};
use serde_json::Value;

use crate::shell::shell_view::ShellView;
use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::input::keyboard::page_answer::PageAnswer;
use crate::system::automation::report::snapshot;

const SCRIPT: &str = include_str!("dialog_page.js");
const TARGET_PREFIX: &str = "page:";
const PRESSED: &str = "true";

pub(super) fn control_of(target: &str) -> Option<&str> {
    target.strip_prefix(TARGET_PREFIX)
}

pub(super) fn report(
    window: AnyWindowHandle,
    reply: &Sender<Outcome>,
    cx: &mut App,
) {
    let taken = match snapshot::of_window(window, cx) {
        Ok(taken) => Box::new(taken),
        Err(error) => return answer(reply, Outcome::failed(error)),
    };
    let asked = ask_dialog(window, cx, |page| list_controls(page, reply, &taken));
    match asked {
        Some(Err(error)) => answer(reply, Outcome::failed(error)),
        Some(Ok(())) => {},
        None => answer(reply, Outcome::Snapshot(taken)),
    }
}

fn list_controls(
    page: &webview::Handle,
    reply: &Sender<Outcome>,
    taken: &snapshot::Snapshot,
) -> webview::Result<()> {
    let pending = PageAnswer::new(reply.clone(), Outcome::Snapshot(Box::new(taken.clone())));
    let listing = Box::new(taken.clone());
    page.ask(&script(&Value::Null), move |listed| {
        pending.give(with_controls(listing.clone(), &listed));
    })
}

pub(super) fn press(
    window: AnyWindowHandle,
    target: &str,
    reply: &Sender<Outcome>,
    cx: &mut App,
) {
    let absent = Outcome::failed(format!("{target:?} is not rendered"));
    let asked = ask_dialog(window, cx, |page| {
        press_control(page, target, (reply, &absent))
    });
    match asked {
        Some(Err(error)) => answer(reply, Outcome::failed(error)),
        Some(Ok(())) => {},
        None => answer(reply, absent),
    }
}

fn press_control(
    page: &webview::Handle,
    target: &str,
    (reply, absent): (&Sender<Outcome>, &Outcome),
) -> webview::Result<()> {
    let pending = PageAnswer::new(reply.clone(), absent.clone());
    let refused = absent.clone();
    let control = Value::from(control_of(target));
    page.ask(&script(&control), move |pressed| {
        let done = (pressed == PRESSED).then_some(Outcome::Done);
        pending.give(done.unwrap_or_else(|| refused.clone()));
    })
}

fn ask_dialog(
    window: AnyWindowHandle,
    cx: &mut App,
    ask: impl FnOnce(&webview::Handle) -> webview::Result<()>,
) -> Option<webview::Result<()>> {
    let asked = window.update(cx, |root, _, cx| {
        let shell = root.downcast::<ShellView>().ok()?;
        let shell = shell.read(cx);
        let composing = shell.new_thread_pane(cx);
        let pane = composing.or_else(|| shell.pane_modal_pane(cx))?;
        shell.pane_host().handle(pane).ok().map(ask)
    });
    asked.ok().flatten()
}

fn script(wanted: &Value) -> String {
    format!("({SCRIPT})({wanted})")
}

fn with_controls(
    mut taken: Box<snapshot::Snapshot>,
    listed: &str,
) -> Outcome {
    let names = match serde_json::from_str::<Vec<String>>(listed) {
        Ok(names) => names,
        Err(error) => return Outcome::failed(error),
    };
    taken.offer(names.iter().map(|name| format!("{TARGET_PREFIX}{name}")));
    Outcome::Snapshot(taken)
}

fn answer(
    reply: &Sender<Outcome>,
    outcome: Outcome,
) {
    if reply.send(outcome).is_err() {
        tracing::debug!("a driver client left before its dialog answered");
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc::{self, Receiver};

    use gpui::TestAppContext;
    use keymap::ShellCommand;
    use protocol::PaneId;

    use super::*;
    use crate::shell::shell_view::test_support::{Opened, in_modal, listed, register, run};

    const CASES: [(&str, Option<&str>); 2] = [("page:Attach", Some("Attach")), ("row-t1", None)];

    fn with_dialog(cx: &mut TestAppContext) -> (Opened, PaneId) {
        let mut opened = listed(cx);
        let chat = opened.pane.clone();
        register(&mut opened, &chat);
        run(&mut opened, ShellCommand::NewTab);
        let composing = in_modal(&opened).expect("the dialog");
        register(&mut opened, &composing);
        (opened, composing)
    }

    fn view_of(
        opened: &Opened,
        pane: &PaneId,
    ) -> webview::Id {
        let shell = opened.shell.clone();
        shell.read_with(&opened.window, |shell, _| {
            shell.pane_host().handle(pane).unwrap().id()
        })
    }

    fn pressed(
        cx: &mut TestAppContext,
        opened: &Opened,
        pane: &PaneId,
        page_reply: &str,
    ) -> Outcome {
        let (reply, answer) = mpsc::channel();
        let window = cx.update(|cx| cx.windows()[0]);
        cx.update(|cx| press(window, "page:Start thread", &reply, cx));
        opened
            .mock
            .answer(view_of(opened, pane), page_reply)
            .unwrap();
        taken(&answer)
    }

    fn taken(answer: &Receiver<Outcome>) -> Outcome {
        answer.try_recv().expect("an answer")
    }

    #[test]
    fn a_page_target_names_its_control_and_another_target_does_not() {
        for (target, control) in CASES {
            assert_eq!(control_of(target), control, "{target}");
        }
    }

    #[gpui::test]
    fn the_snapshot_offers_the_controls_of_the_open_dialog_s_page(cx: &mut TestAppContext) {
        let (opened, pane) = with_dialog(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        let (reply, answer) = mpsc::channel();
        cx.update(|cx| report(window, &reply, cx));
        assert!(answer.try_recv().is_err(), "waits for the page");
        opened
            .mock
            .answer(view_of(&opened, &pane), r#"["Attach","Start thread"]"#)
            .unwrap();
        let text = serde_json::to_value(taken(&answer)).unwrap();
        let targets = text["targets"].as_array().unwrap();
        for target in ["page:Attach", "page:Start thread"] {
            assert!(targets.iter().any(|held| held == target), "{targets:?}");
        }
    }

    #[gpui::test]
    fn a_page_that_drops_the_question_leaves_the_snapshot_without_its_controls(
        cx: &mut TestAppContext
    ) {
        let (_opened, _) = with_dialog(cx);
        let window = cx.update(|cx| cx.windows()[0]);
        let (reply, answer) = mpsc::channel();
        cx.update(|cx| report(window, &reply, cx));
        cx.update(|cx| report(window, &reply, cx));
        let text = serde_json::to_value(taken(&answer)).unwrap();
        assert_eq!(text["modal"]["name"], "new-thread");
    }

    fn with_panel(cx: &mut TestAppContext) -> (Opened, PaneId) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let panel = sidebar::ExtensionPanel::new("git", "changes");
            let mode = sidebar::Mode::Extension(panel);
            shell
                .sidebar
                .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
        });
        opened.window.run_until_parked();
        shell.update(&mut opened.window, ShellView::refresh);
        opened.window.run_until_parked();
        (opened, PaneId::new("sidebar:git.changes").unwrap())
    }

    #[gpui::test]
    fn a_control_of_the_shown_sidebar_panel_is_pressed_when_no_dialog_is_open(
        cx: &mut TestAppContext
    ) {
        let (opened, pane) = with_panel(cx);
        assert_eq!(pressed(cx, &opened, &pane, "true"), Outcome::Done);
    }

    #[gpui::test]
    fn a_control_is_pressed_in_the_dialog_s_page_and_an_absent_one_is_not_rendered(
        cx: &mut TestAppContext
    ) {
        let (opened, pane) = with_dialog(cx);
        assert_eq!(pressed(cx, &opened, &pane, "true"), Outcome::Done);
        assert_eq!(
            pressed(cx, &opened, &pane, "false"),
            Outcome::failed("\"page:Start thread\" is not rendered")
        );
    }
}
