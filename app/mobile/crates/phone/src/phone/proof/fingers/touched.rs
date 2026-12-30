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

    const ACROSS: (f32, f32) = (0.0, 9.0);
    const ALONG: (f32, f32) = (1.0, 2.0);

    fn told((before, after): (f32, f32)) -> sheet::Reach {
        sheet::Reach { before, after }
    }

    fn known((before, after): (f32, f32)) -> Reach {
        Reach { before, after }
    }

    #[test]
    fn only_the_question_about_a_finger_has_a_touch() {
        let asked = Answer::FindSwipe {
            at: Point { x: 20.0, y: 400.0 },
            movement: Point { x: 300.0, y: 4.0 },
            across: told(ACROSS),
            along: told(ALONG),
        };
        let want = Touch {
            x: 20.0,
            movement: (300.0, 4.0),
            across: known(ACROSS),
            along: known(ALONG),
        };
        assert_eq!(touch(&asked), Some(want));
        assert_eq!(touch(&Answer::Closed), None);
    }
}
