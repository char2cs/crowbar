use crate::automation::frame::Frame;
use crate::automation::outcome::Outcome;
use crate::automation::reply::Reply;

pub(crate) fn parse(line: &str) -> Result<Frame, Reply> {
    serde_json::from_str::<Frame>(line).map_err(|error| Reply {
        id: id_of(line),
        outcome: Outcome::failed(error),
    })
}

fn id_of(line: &str) -> u64 {
    serde_json::from_str::<serde_json::Value>(line)
        .ok()
        .and_then(|value| value.get("id").and_then(serde_json::Value::as_u64))
        .unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::automation::click::Click;
    use crate::automation::click_button::ClickButton;
    use crate::automation::drag::Drag;
    use crate::automation::request::Request;

    #[test]
    fn every_operation_parses_with_its_id() {
        let cases: Vec<(&str, u64, Request)> = vec![
            (r#"{"id":1,"op":"ready"}"#, 1, Request::Ready),
            (
                r#"{"id":2,"op":"keys","chord":"mod+n"}"#,
                2,
                Request::Keys {
                    chord: "mod+n".into(),
                },
            ),
            (
                r#"{"id":3,"op":"type","text":"hi"}"#,
                3,
                Request::Type { text: "hi".into() },
            ),
            (
                r#"{"id":4,"op":"clock.advance","millis":500}"#,
                4,
                Request::ClockAdvance { millis: 500 },
            ),
            (r#"{"id":5,"op":"screenshot"}"#, 5, Request::Screenshot),
            (r#"{"id":11,"op":"snapshot"}"#, 11, Request::Snapshot),
            (r#"{"id":6,"op":"quit"}"#, 6, Request::Quit),
        ];
        for (line, id, request) in cases {
            let frame = parse(line).unwrap();
            assert_eq!((frame.id, frame.request), (id, request), "{line}");
        }
    }

    #[test]
    fn click_operations_parse_with_their_target_and_options() {
        let cases: Vec<(&str, u64, Request)> = vec![
            (
                r#"{"id":9,"op":"click","target":"projects-retry"}"#,
                9,
                Request::Click(Click {
                    target: "projects-retry".into(),
                    button: ClickButton::Left,
                    count: None,
                }),
            ),
            (
                r#"{"id":10,"op":"click","target":"row","button":"right","count":2}"#,
                10,
                Request::Click(Click {
                    target: "row".into(),
                    button: ClickButton::Right,
                    count: Some(2),
                }),
            ),
        ];
        for (line, id, request) in cases {
            let frame = parse(line).unwrap();
            assert_eq!((frame.id, frame.request), (id, request), "{line}");
        }
    }

    #[test]
    fn drag_and_menu_operations_parse_with_their_targets() {
        let cases: Vec<(&str, u64, Request)> = vec![
            (
                r#"{"id":12,"op":"drag","from":"row","to":"tab"}"#,
                12,
                Request::Drag(Drag {
                    from: "row".into(),
                    to: "tab".into(),
                }),
            ),
            (
                r#"{"id":14,"op":"clipboard.set","text":"hi"}"#,
                14,
                Request::ClipboardSet(serde_json::from_str(r#"{"text":"hi"}"#).unwrap()),
            ),
            (
                r#"{"id":13,"op":"menu","path":["Crowbar","Quit Crowbar"]}"#,
                13,
                Request::Menu {
                    path: vec!["Crowbar".into(), "Quit Crowbar".into()],
                },
            ),
        ];
        for (line, id, request) in cases {
            let frame = parse(line).unwrap();
            assert_eq!((frame.id, frame.request), (id, request), "{line}");
        }
    }

    #[test]
    fn pane_operations_parse_with_their_target() {
        let cases: Vec<(&str, u64, Request)> = vec![
            (
                r#"{"id":7,"op":"pane.query","pane":"p1","label":"Send"}"#,
                7,
                Request::PaneQuery {
                    pane: "p1".into(),
                    label: "Send".into(),
                },
            ),
            (
                r#"{"id":8,"op":"pane.eval","pane":"p1","script":"1+1"}"#,
                8,
                Request::PaneEval {
                    pane: "p1".into(),
                    script: "1+1".into(),
                },
            ),
        ];
        for (line, id, request) in cases {
            let frame = parse(line).unwrap();
            assert_eq!((frame.id, frame.request), (id, request), "{line}");
        }
    }

    #[test]
    fn a_bad_line_is_refused_under_the_id_it_carried() {
        const CASES: &[(&str, u64)] = &[
            ("not json", 0),
            (r#"{"id":7,"op":"dance"}"#, 7),
            (r#"{"id":8,"op":"keys"}"#, 8),
            (r#"{"id":9,"op":"drag","from":"a"}"#, 9),
            (r#"{"id":11,"op":"menu"}"#, 11),
            (r#"{"id":10,"op":"pane.query","pane":"p1"}"#, 10),
            (r#"{"op":"ready"}"#, 0),
        ];
        for &(line, id) in CASES {
            let reply = parse(line).unwrap_err();
            assert_eq!(reply.id, id, "{line}");
            assert!(matches!(reply.outcome, Outcome::Failed { .. }), "{line}");
        }
    }

    #[test]
    fn replies_serialise_flat_with_their_status() {
        let cases = [
            (Outcome::Done, r#"{"id":9,"status":"ok"}"#),
            (
                Outcome::Elements {
                    elements: vec![serde_json::json!({"name": "Send"})],
                },
                r#"{"id":9,"status":"elements","elements":[{"name":"Send"}]}"#,
            ),
            (
                Outcome::Value { value: "2".into() },
                r#"{"id":9,"status":"value","value":"2"}"#,
            ),
            (
                Outcome::Screenshot {
                    png_base64: "AA==".into(),
                },
                r#"{"id":9,"status":"screenshot","png_base64":"AA=="}"#,
            ),
            (
                Outcome::failed("no"),
                r#"{"id":9,"status":"error","message":"no"}"#,
            ),
        ];
        for (outcome, expected) in cases {
            let text = serde_json::to_string(&Reply { id: 9, outcome }).unwrap();
            assert_eq!(text, expected);
        }
    }
}
