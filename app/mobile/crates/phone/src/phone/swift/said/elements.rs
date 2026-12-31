use gpui::{Bounds, Pixels};
use sheet::{Element, ElementRole, ElementState, Frame, Request};
use ui::{PartRole, PartState, ReadPart};

#[must_use]
pub fn elements(
    times_at_rest: u64,
    parts: Vec<ReadPart>,
) -> Request {
    Request::Elements {
        times_at_rest,
        items: parts.into_iter().map(element).collect(),
    }
}

fn element(part: ReadPart) -> Element {
    Element {
        id: part.id.into(),
        frame: frame(part.frame),
        label: part.label.into(),
        role: role(part.role),
        value: part.value.map(Into::into),
        states: part.states.into_iter().map(state).collect(),
    }
}

fn role(role: PartRole) -> ElementRole {
    match role {
        PartRole::Button => ElementRole::Button,
        PartRole::Heading => ElementRole::Heading,
        PartRole::Text => ElementRole::Text,
        PartRole::Field => ElementRole::Field,
        PartRole::Search => ElementRole::Search,
        PartRole::Tab => ElementRole::Tab,
        PartRole::Image => ElementRole::Image,
    }
}

fn state(state: PartState) -> ElementState {
    match state {
        PartState::Selected => ElementState::Selected,
        PartState::Disabled => ElementState::Disabled,
        PartState::Expanded => ElementState::Expanded,
        PartState::Collapsed => ElementState::Collapsed,
    }
}

#[must_use]
pub fn frame(bounds: Bounds<Pixels>) -> Frame {
    Frame {
        x: bounds.origin.x.into(),
        y: bounds.origin.y.into(),
        width: bounds.size.width.into(),
        height: bounds.size.height.into(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    type Told<'a> = (PartRole, Option<&'a str>, Option<PartState>);
    type Case = (Told<'static>, &'static str, &'static str, &'static str);

    const DISABLED: Option<PartState> = Some(PartState::Disabled);
    const SELECTED: Option<PartState> = Some(PartState::Selected);
    const EXPANDED: Option<PartState> = Some(PartState::Expanded);
    const COLLAPSED: Option<PartState> = Some(PartState::Collapsed);
    const CASES: [Case; 9] = [
        (
            (PartRole::Button, None, DISABLED),
            "button",
            "null",
            r#""disabled""#,
        ),
        ((PartRole::Heading, None, None), "heading", "null", ""),
        ((PartRole::Text, None, None), "text", "null", ""),
        ((PartRole::Field, Some("a"), None), "field", r#""a""#, ""),
        ((PartRole::Search, None, None), "search", "null", ""),
        (
            (PartRole::Button, None, EXPANDED),
            "button",
            "null",
            r#""expanded""#,
        ),
        (
            (PartRole::Button, None, COLLAPSED),
            "button",
            "null",
            r#""collapsed""#,
        ),
        (
            (PartRole::Tab, None, SELECTED),
            "tab",
            "null",
            r#""selected""#,
        ),
        ((PartRole::Image, None, None), "image", "null", ""),
    ];

    fn part((role, value, state): Told<'static>) -> ReadPart {
        let frame = Bounds::new(point(px(12.0), px(60.0)), size(px(44.0), px(40.0)));
        let part = ReadPart::new("back-thread", "Back", role);
        part.valued(value).in_state(state).at(frame)
    }

    #[test]
    fn a_part_becomes_an_element_of_its_kind() {
        let frame = r#"{"x":12.0,"y":60.0,"width":44.0,"height":40.0}"#;
        for (told, want, value, states) in CASES {
            let said = elements(3, vec![part(told)]).to_json().unwrap();
            let item = format!(
                r#"{{"id":"back-thread","frame":{frame},"label":"Back","role":"{want}","value":{value},"states":[{states}]}}"#
            );
            let want = format!(r#"{{"kind":"elements","timesAtRest":3,"items":[{item}]}}"#);
            assert_eq!(said, want);
        }
    }
}
