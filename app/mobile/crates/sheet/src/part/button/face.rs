use serde::{Deserialize, Serialize};

use crate::part::button::drawn::Drawn;
use crate::part::button::mark::Mark;
use crate::part::button::symbol::Symbol;
use crate::part::element::element_state::ElementState;

const WHOLE: f32 = 1.0;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Face {
    pub id: String,
    pub label: String,
    pub marks: Vec<Mark>,
    pub states: Vec<ElementState>,
}

impl Face {
    #[must_use]
    pub fn new(
        (id, label): (&str, &str),
        icon: impl Drawn,
    ) -> Self {
        let mark = Mark {
            symbol: Symbol::of(icon),
            share: WHOLE,
        };
        Self {
            id: id.to_owned(),
            label: label.to_owned(),
            marks: vec![mark],
            states: Vec::new(),
        }
    }

    #[must_use]
    pub fn in_state(
        mut self,
        state: Option<ElementState>,
    ) -> Self {
        self.states.extend(state);
        self
    }

    #[must_use]
    pub fn seen_by(
        mut self,
        share: f32,
    ) -> Self {
        self.marks.iter_mut().for_each(|mark| mark.share *= share);
        self
    }

    #[must_use]
    pub fn share(&self) -> f32 {
        self.marks.iter().map(|mark| mark.share).sum()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::Drawing;

    #[test]
    fn a_face_is_whole_until_less_of_it_is_seen() {
        let face = Face::new(("back", "Back"), Drawing("CaretLeft"));
        assert_eq!((face.share(), face.states.as_slice()), (1.0, [].as_slice()));
        let face = face
            .in_state(None)
            .in_state(Some(ElementState::Selected))
            .seen_by(0.5)
            .seen_by(0.5);
        assert_eq!(face.states, [ElementState::Selected]);
        assert!((face.share() - 0.25).abs() < f32::EPSILON);
    }
}
