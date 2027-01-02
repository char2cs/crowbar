use std::rc::Rc;

use sheet::Running;

type Key = (Option<usize>, f32);
type Drawn = (Key, Rc<Running>);

const LEAST: f32 = 90.0;
const BELOW: f32 = 10.0;

pub(crate) struct Card {
    pub(crate) sought: String,
    pub(crate) raised: bool,
    pub(crate) height: f32,
    drawn: Option<Drawn>,
}

impl Default for Card {
    fn default() -> Self {
        Self {
            sought: String::new(),
            raised: false,
            height: LEAST,
            drawn: None,
        }
    }
}

impl Card {
    pub(crate) fn room(&self) -> f32 {
        self.height + BELOW
    }

    pub(crate) fn told(&self) -> Option<Rc<Running>> {
        let (_, told) = self.drawn.as_ref()?;
        Some(Rc::clone(told))
    }

    pub(crate) fn forget(&mut self) {
        self.drawn = None;
    }

    pub(crate) fn turns(&self) -> bool {
        matches!(self.drawn, Some(((Some(_), _), _)))
    }

    pub(crate) fn is_drawn_in(
        &self,
        turn: usize,
        scale: f32,
    ) -> bool {
        let drawn = self.drawn.as_ref();
        drawn.is_some_and(|(key, _)| is_current(*key, (turn, scale)))
    }

    pub(crate) fn draw(
        &mut self,
        key: Key,
        running: Running,
    ) {
        self.drawn = Some((key, Rc::new(running)));
    }
}

fn is_current(
    (at, drawn): Key,
    (turn, scale): (usize, f32),
) -> bool {
    at.is_none_or(|at| at == turn) && (drawn - scale).abs() < f32::EPSILON
}

#[cfg(test)]
mod tests {
    use sheet::RunningText;

    use super::*;

    fn nothing() -> Running {
        Running {
            computer: String::new(),
            space: String::new(),
            rows: Vec::new(),
            more: None,
            spaces: Vec::new(),
            empty: None,
            search: String::new(),
            new_thread: String::new(),
            heading: None,
            text: RunningText::default(),
        }
    }

    #[test]
    fn it_is_drawn_again_when_a_line_turns_the_text_grows_or_something_changed() {
        let mut card = Card::default();
        assert!(!card.is_drawn_in(0, 1.0));
        card.draw((None, 1.0), nothing());
        assert!(
            card.is_drawn_in(0, 1.0) && card.is_drawn_in(7, 1.0),
            "nothing turns"
        );
        assert!(!card.is_drawn_in(0, 2.0), "the text grew");
        card.draw((Some(7), 1.0), nothing());
        assert!(card.is_drawn_in(7, 1.0) && !card.is_drawn_in(8, 1.0) && card.turns());
        card.forget();
        assert!(!card.is_drawn_in(7, 1.0) && card.told().is_none());
    }
}
