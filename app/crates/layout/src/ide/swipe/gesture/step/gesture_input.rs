use crate::ide::swipe::facts::scroll_facts::ScrollFacts;
use crate::ide::swipe::facts::swipe_part::SwipePart;

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum GestureInput {
    Touch {
        part: SwipePart,
        point: (f32, f32),
    },
    Move {
        finger: (f32, f32),
        scroll: (f32, f32),
        at: f64,
    },
    Probed {
        serial: u64,
        facts: ScrollFacts,
    },
    Lift {
        at: f64,
    },
    Cancel,
}
