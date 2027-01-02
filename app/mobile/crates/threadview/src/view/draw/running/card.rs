use std::rc::Rc;

use sheet::Running;

type Drawn = (Option<usize>, Rc<Running>);

const LEAST: f32 = 84.0;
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
        matches!(self.drawn, Some((Some(_), _)))
    }

    pub(crate) fn is_drawn_in(
        &self,
        turn: usize,
    ) -> bool {
        let drawn = self.drawn.as_ref();
        drawn.is_some_and(|(at, _)| at.is_none_or(|at| at == turn))
    }

    pub(crate) fn draw(
        &mut self,
        turn: Option<usize>,
        running: Running,
    ) {
        self.drawn = Some((turn, Rc::new(running)));
    }
}

#[cfg(test)]
mod tests {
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
        }
    }

    #[test]
    fn it_is_drawn_again_when_a_line_turns_or_something_changed() {
        let mut card = Card::default();
        assert!(!card.is_drawn_in(0));
        card.draw(None, nothing());
        assert!(card.is_drawn_in(0) && card.is_drawn_in(7), "nothing turns");
        card.draw(Some(7), nothing());
        assert!(card.is_drawn_in(7) && !card.is_drawn_in(8) && card.turns());
        card.forget();
        assert!(!card.is_drawn_in(7) && card.told().is_none());
    }
}
