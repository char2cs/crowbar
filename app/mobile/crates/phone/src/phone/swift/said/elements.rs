use gpui::{Bounds, Pixels};
use sheet::{Element, ElementRole, ElementState, Frame, Request};
use ui::{PartRole, Pose, ReadPart};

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
    let selected = part.chosen == Pose::On;
    Element {
        id: part.id.into(),
        frame: frame(part.frame),
        label: part.label.into(),
        role: role(part.role),
        value: None,
        states: selected
            .then_some(ElementState::Selected)
            .into_iter()
            .collect(),
    }
}

fn role(role: PartRole) -> ElementRole {
    match role {
        PartRole::Button => ElementRole::Button,
        PartRole::Heading => ElementRole::Heading,
        PartRole::Text => ElementRole::Text,
        PartRole::Field => ElementRole::Field,
        PartRole::Tab => ElementRole::Tab,
    }
}

fn frame(bounds: Bounds<Pixels>) -> Frame {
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

    fn part((role, chosen): (PartRole, Pose)) -> ReadPart {
        ReadPart {
            id: "back-thread".into(),
            label: "Back".into(),
            role,
            chosen,
            frame: Bounds::new(point(px(12.0), px(60.0)), size(px(44.0), px(40.0))),
        }
    }

    #[test]
    fn a_part_becomes_an_element_of_its_kind() {
        type Case<'a> = (PartRole, Pose, &'a str, &'a str);
        const CASES: [Case<'_>; 5] = [
            (PartRole::Button, Pose::Off, "button", ""),
            (PartRole::Heading, Pose::Off, "heading", ""),
            (PartRole::Text, Pose::Off, "text", ""),
            (PartRole::Field, Pose::Off, "field", ""),
            (PartRole::Tab, Pose::On, "tab", r#""selected""#),
        ];
        let frame = r#"{"x":12.0,"y":60.0,"width":44.0,"height":40.0}"#;
        for (role, chosen, want, states) in CASES {
            let said = elements(3, vec![part((role, chosen))]).to_json().unwrap();
            let item = format!(
                r#"{{"id":"back-thread","frame":{frame},"label":"Back","role":"{want}","value":null,"states":[{states}]}}"#
            );
            let want = format!(r#"{{"kind":"elements","timesAtRest":3,"items":[{item}]}}"#);
            assert_eq!(said, want);
        }
    }
}
