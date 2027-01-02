use sheet::{Capsule, Frame, Link, Request};
use stageview::Column;

const HEIGHT: f32 = 44.0;
const WIDEST: f32 = 360.0;
const UNDER_THE_BUTTONS: f32 = 10.0;
const EDGE: f32 = 12.0;

#[must_use]
pub fn capsule(
    (link, name): (Link, &str),
    column: Column,
) -> Request {
    let room = column.room;
    let width = (room.width - EDGE * 2.0).min(WIDEST);
    let frame = Frame {
        x: room.x + (room.width - width) / 2.0,
        y: room.y + UNDER_THE_BUTTONS,
        width,
        height: HEIGHT,
    };
    Request::Capsule(Capsule {
        link,
        frame,
        clip: column.seen,
        word: word(link).to_owned(),
        name: name.to_owned(),
        label: label((link, name)),
    })
}

#[must_use]
pub fn label((link, name): (Link, &str)) -> String {
    format!("{} to {name}", word(link))
}

fn word(link: Link) -> &'static str {
    match link {
        Link::Reconnecting => "Reconnecting",
        Link::Connected => "Connected",
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn frame_in(
        x: f32,
        width: f32,
    ) -> Frame {
        let room = Frame {
            x,
            y: 112.0,
            width,
            height: 762.0,
        };
        let said = capsule(
            (Link::Connected, "Studio"),
            Column {
                room,
                seen: room,
                round: (0.0, 0.0),
            },
        );
        let Request::Capsule(said) = said else {
            panic!("{said:?}");
        };
        assert_eq!(said.label, "Connected to Studio");
        said.frame
    }

    #[test]
    fn the_capsule_stands_in_the_middle_ten_points_under_the_buttons() {
        for ((x, width), (left, wide)) in [
            ((0.0, 402.0), (21.0, 360.0)),
            ((88.0, 402.0), (109.0, 360.0)),
            ((0.0, 320.0), (12.0, 296.0)),
        ] {
            let frame = frame_in(x, width);
            assert_eq!((frame.x, frame.width), (left, wide));
            assert_eq!((frame.y, frame.height), (122.0, 44.0));
        }
    }
}
