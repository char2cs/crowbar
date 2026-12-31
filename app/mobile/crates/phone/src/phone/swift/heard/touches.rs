use gpui::{Pixels, Point, px};
use sheet::Answer;
use stage::{Reach, Touch};

#[must_use]
pub fn touch(asked: &Answer) -> Option<(Touch, Point<Pixels>)> {
    let Answer::FindSwipe {
        at,
        movement,
        across,
        along,
    } = asked
    else {
        return None;
    };
    let touch = Touch {
        x: at.x,
        movement: (movement.x, movement.y),
        across: reach(*across),
        along: reach(*along),
    };
    Some((touch, point(*at)))
}

#[must_use]
pub fn point(at: sheet::Point) -> Point<Pixels> {
    gpui::point(px(at.x), px(at.y))
}

fn reach(told: sheet::Reach) -> Reach {
    Reach {
        before: told.before,
        after: told.after,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const ASKED: &str = r#"{"kind":"findSwipe","at":{"x":7,"y":90},"movement":{"x":12,"y":1},"across":{"before":1,"after":2},"along":{"before":3,"after":4}}"#;

    #[test]
    fn only_a_question_about_a_swipe_holds_a_touch() {
        let (touch, at) = touch(&Answer::from_json(ASKED).unwrap()).unwrap();
        assert_eq!(at, gpui::point(px(7.0), px(90.0)));
        assert_eq!((touch.x, touch.movement), (7.0, (12.0, 1.0)));
        assert_eq!((touch.across.before, touch.across.after), (1.0, 2.0));
        assert_eq!((touch.along.before, touch.along.after), (3.0, 4.0));
        assert_eq!(super::touch(&Answer::NewThread), None);
    }
}
