use sheet::{Answer, Point};
use stage::{Reach, Touch};

#[must_use]
pub fn touch(asked: &Answer) -> Option<Touch> {
    let Answer::FindSwipe {
        at,
        movement: Point { x, y },
        across,
        along,
    } = asked
    else {
        return None;
    };
    Some(Touch {
        x: at.x,
        movement: (*x, *y),
        across: reach(*across),
        along: reach(*along),
    })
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
        let touch = touch(&Answer::from_json(ASKED).unwrap()).unwrap();
        assert_eq!((touch.x, touch.movement), (7.0, (12.0, 1.0)));
        assert_eq!((touch.across.before, touch.across.after), (1.0, 2.0));
        assert_eq!((touch.along.before, touch.along.after), (3.0, 4.0));
        assert_eq!(super::touch(&Answer::NewThread), None);
    }
}
