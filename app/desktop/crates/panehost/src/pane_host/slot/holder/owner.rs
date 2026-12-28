use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use protocol::PaneId;

use crate::pane_host::slot::holder::owned_pane::OwnedPane;
use crate::pane_host::slot::holder::token::Token;

#[derive(Debug, Clone, Default)]
pub(crate) struct Owner {
    state: Arc<Mutex<OwnedPane>>,
    token: Token,
}

impl Owner {
    pub(crate) fn new(token: Token) -> Self {
        Self {
            state: Arc::default(),
            token,
        }
    }

    pub(crate) fn token(&self) -> &Token {
        &self.token
    }

    pub(crate) fn assign(
        &self,
        pane: PaneId,
    ) -> u64 {
        let mut state = self.lock();
        state.generation += 1;
        state.pane = Some(pane);
        state.generation
    }

    pub(crate) fn clear(&self) {
        let mut state = self.lock();
        state.generation += 1;
        state.pane = None;
    }

    pub(crate) fn current(&self) -> Option<PaneId> {
        self.lock().pane.clone()
    }

    pub(crate) fn press(&self) {
        self.lock().pressed = true;
    }

    pub(crate) fn take_press(&self) -> bool {
        std::mem::take(&mut self.lock().pressed)
    }

    pub(crate) fn resolve(
        &self,
        (token, generation): (&str, u64),
    ) -> Option<PaneId> {
        let state = self.lock();
        state
            .pane
            .clone()
            .filter(|_| self.token.matches(token) && state.generation == generation)
    }

    fn lock(&self) -> MutexGuard<'_, OwnedPane> {
        self.state.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn assignment_is_shared_between_clones() {
        let owner = Owner::default();
        let reader = owner.clone();
        assert_eq!(reader.current(), None, "starts free");
        owner.assign(PaneId::new("p1").unwrap());
        assert_eq!(reader.current(), PaneId::new("p1").ok(), "assigned");
        owner.clear();
        assert_eq!(reader.current(), None, "cleared");
    }

    fn a_press_is_taken_once_by_whoever_shares_the_view() {
        let owner = Owner::default();
        let reader = owner.clone();
        assert!(!reader.take_press(), "nobody pressed");
        owner.press();
        assert_eq!([reader.take_press(), owner.take_press()], [true, false]);
    }

    fn only_the_current_generation_resolves_for_the_view_token() {
        let owner = Owner::new(Token::random().unwrap());
        let token = owner.token().as_str().to_owned();
        let first = owner.assign(PaneId::new("p1").unwrap());
        let found = |generation| owner.resolve((&token, generation));
        assert_eq!(found(first), PaneId::new("p1").ok(), "current page");
        let second = owner.assign(PaneId::new("p2").unwrap());
        assert_eq!(found(first), None, "the previous page is stale");
        assert_eq!(found(second), PaneId::new("p2").ok(), "new page");
        assert_eq!(owner.resolve(("", second)), None, "no token");
        owner.clear();
        assert_eq!(found(second), None, "nobody owns it");
    }

    const CASES: [fn(); 3] = [
        assignment_is_shared_between_clones,
        a_press_is_taken_once_by_whoever_shares_the_view,
        only_the_current_generation_resolves_for_the_view_token,
    ];

    #[test]
    fn whoever_shares_a_view_knows_its_pane_and_its_press() {
        for case in CASES {
            case();
        }
    }
}
