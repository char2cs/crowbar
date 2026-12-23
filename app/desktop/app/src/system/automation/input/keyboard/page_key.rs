use std::sync::mpsc::Sender;

use gpui::{App, ClipboardEntry, ClipboardItem, Keystroke};
use serde_json::json;

use crate::shell::shell_view::ShellView;
use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::input::keyboard::page_answer::PageAnswer;

const KEY_SCRIPT: &str = include_str!("page_key.js");
const DELIVERED: &str = "true";
const PASTE_KEY: &str = "v";
pub(crate) const NO_TYPING_TARGET: &str = "no page is ready to take typed text";

pub(crate) fn deliver(
    root: &gpui::AnyView,
    strokes: &[Keystroke],
    reply: &Sender<Outcome>,
    cx: &App,
) {
    if strokes.is_empty() {
        return answer(reply, Outcome::Done);
    }
    let Ok(shell) = root.clone().downcast::<ShellView>() else {
        return answer(reply, Outcome::Done);
    };
    let shell = shell.read(cx);
    if focused_is_native(shell, cx) {
        return answer(reply, undelivered(strokes));
    }
    let Some(pane) = receiving_pane(shell, cx) else {
        return answer(reply, Outcome::failed(NO_TYPING_TARGET));
    };
    let Ok(handle) = shell.pane_host().handle(&pane) else {
        return answer(reply, Outcome::failed(NO_TYPING_TARGET));
    };
    let pending = PageAnswer::new(reply.clone(), Outcome::failed(NO_TYPING_TARGET));
    let clipboard = cx.read_from_clipboard();
    let asked = handle.ask(&script(strokes, clipboard.as_ref()), move |text| {
        pending.give(outcome_of(&text));
    });
    if let Err(error) = asked {
        answer(reply, Outcome::failed(error));
    }
}

fn undelivered(strokes: &[Keystroke]) -> Outcome {
    if strokes.iter().any(|stroke| stroke.key_char.is_some()) {
        return Outcome::failed(NO_TYPING_TARGET);
    }
    Outcome::Done
}

fn outcome_of(page_reply: &str) -> Outcome {
    if page_reply == DELIVERED {
        return Outcome::Done;
    }
    Outcome::failed(NO_TYPING_TARGET)
}

fn answer(
    reply: &Sender<Outcome>,
    outcome: Outcome,
) {
    if reply.send(outcome).is_err() {
        tracing::debug!("a driver client left before its keys reached the page");
    }
}

fn receiving_pane(
    shell: &ShellView,
    cx: &App,
) -> Option<protocol::PaneId> {
    if let Some(composing) = shell.new_thread_pane(cx) {
        return Some(composing.clone());
    }
    focused_pane(shell, cx)
}

fn focused_pane(
    shell: &ShellView,
    cx: &App,
) -> Option<protocol::PaneId> {
    let sources = shell.automation_sources(cx);
    let space = sources.state.space();
    let focused = sources.state.layout().showing(&space)?.focused()?;
    protocol::PaneId::new(focused.to_string()).ok()
}

fn focused_is_native(
    shell: &ShellView,
    cx: &App,
) -> bool {
    focused_pane(shell, cx).is_some_and(|pane| shell.automation_is_native(&pane))
}

fn script(
    strokes: &[Keystroke],
    clipboard: Option<&ClipboardItem>,
) -> String {
    let literal: Vec<_> = strokes
        .iter()
        .map(|stroke| stroke_literal(stroke, clipboard))
        .collect();
    format!("({KEY_SCRIPT})({})", json!(literal))
}

fn stroke_literal(
    stroke: &Keystroke,
    clipboard: Option<&ClipboardItem>,
) -> serde_json::Value {
    let primary = stroke.modifiers.control || stroke.modifiers.platform;
    let pastes = stroke.key == PASTE_KEY && primary;
    let paste = clipboard.filter(|_| pastes).and_then(pasted);
    json!({
        "paste": paste,
        "key": stroke.key,
        "text": stroke.key_char,
        "control": stroke.modifiers.control,
        "alt": stroke.modifiers.alt,
        "shift": stroke.modifiers.shift,
        "platform": stroke.modifiers.platform,
    })
}

fn pasted(clipboard: &ClipboardItem) -> Option<serde_json::Value> {
    let image = clipboard.entries().iter().find_map(|entry| match entry {
        ClipboardEntry::Image(image) => Some(image),
        _ => None,
    });
    if let Some(image) = image {
        return Some(json!({"mime": image.format().mime_type(), "bytes": image.bytes()}));
    }
    clipboard.text().map(|text| json!({"text": text}))
}

#[cfg(test)]
mod tests {
    use gpui::Modifiers;

    use super::*;

    fn stroke(
        key: &str,
        text: Option<&str>,
    ) -> Keystroke {
        Keystroke {
            modifiers: Modifiers::default(),
            key: key.into(),
            key_char: text.map(Into::into),
        }
    }

    #[test]
    fn strokes_become_a_script_that_replays_them_in_the_page() {
        let built = script(&[stroke("a", Some("A")), stroke("enter", None)], None);
        assert!(built.starts_with("((strokes) =>"), "{built}");
        for part in [
            r#""key":"a""#,
            r#""text":"A""#,
            r#""key":"enter""#,
            r#""text":null"#,
        ] {
            assert!(built.contains(part), "{part}");
        }
    }

    #[test]
    fn a_paste_chord_carries_what_the_clipboard_holds_and_no_other_key_does() {
        let held = ClipboardItem::new_string("pasted".into());
        let image = gpui::Image::from_bytes(gpui::ImageFormat::Png, vec![1, 2]);
        let picture = ClipboardItem::new_image(&image);
        let mut paste = stroke("v", None);
        paste.modifiers = Modifiers::control();
        let cases = [
            (&paste, &held, json!({"text": "pasted"})),
            (
                &paste,
                &picture,
                json!({"mime": "image/png", "bytes": [1, 2]}),
            ),
            (&stroke("v", Some("v")), &held, serde_json::Value::Null),
        ];
        for (pressed, clipboard, expected) in cases {
            let literal = stroke_literal(pressed, Some(clipboard));
            assert_eq!(literal["paste"], expected, "{pressed:?}");
        }
    }

    #[test]
    fn the_page_script_refuses_a_paste_until_an_editable_element_has_focus() {
        let built = script(&[stroke("left", None)], None);
        assert!(
            built.contains("!!stroke.text || stroke.key === 'enter' || !!stroke.paste"),
            "{built}"
        );
    }

    #[test]
    fn only_typed_text_needs_a_page_to_land_in() {
        let cases = [
            (
                vec![stroke("h", Some("h"))],
                Outcome::failed(NO_TYPING_TARGET),
            ),
            (vec![stroke("left", None)], Outcome::Done),
        ];
        for (strokes, expected) in cases {
            assert_eq!(undelivered(&strokes), expected, "{strokes:?}");
        }
    }

    #[test]
    fn the_page_script_refuses_before_the_document_is_complete_and_mounted() {
        let built = script(&[stroke("left", None)], None);
        let guard = built
            .find("document.readyState === 'complete'")
            .expect("the script waits for a complete document");
        let mounted = built
            .find("getElementById('root')?.firstElementChild")
            .expect("the script waits for the page to mount");
        let first_key = built
            .find("dispatchEvent")
            .expect("the script presses keys");
        assert!(guard < first_key && mounted < first_key, "{built}");
        assert!(built.contains("if (!mounted) return false;"), "{built}");
    }

    #[test]
    fn the_page_script_refuses_typed_text_until_an_editable_element_has_focus() {
        let built = script(&[stroke("h", Some("h"))], None);
        let focus_guard = built
            .find("if (submitsInput && !editable(document.activeElement)) return false;")
            .expect("the script waits for an editable focus target");
        let first_key = built
            .find("dispatchEvent")
            .expect("the script presses keys");
        assert!(focus_guard < first_key, "{built}");
        assert!(built.contains("stroke.key === 'enter'"), "{built}");
    }

    #[test]
    fn the_page_script_places_the_caret_in_an_editor_before_its_first_typed_character() {
        let built = script(&[stroke("h", Some("h"))], None);
        let caret_guard = built
            .find("if (submitsInput && !caretWithin(document.activeElement))")
            .expect("the script waits for the caret to sit inside the editor");
        let place = built
            .find("placeCaret(document.activeElement);")
            .expect("the script moves the caret into the editor");
        let first_key = built
            .find("dispatchEvent")
            .expect("the script presses keys");
        assert!(caret_guard < place && place < first_key, "{built}");
    }

    #[test]
    fn the_page_answer_decides_the_outcome() {
        assert_eq!(outcome_of("true"), Outcome::Done);
        assert_eq!(outcome_of("false"), Outcome::failed(NO_TYPING_TARGET));
    }
}
