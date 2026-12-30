use crate::model::live::owner_slot;
use crate::model::live::{Follower, State};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Origin {
    pub window: Follower,
    pub thread: Option<String>,
}

impl Origin {
    pub(crate) fn of(
        state: &State,
        window: Follower,
    ) -> Self {
        Self {
            window,
            thread: state
                .panels
                .chat_of(window)
                .and_then(owner_slot::thread_of)
                .map(str::to_owned),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn an_origin_names_the_window_and_the_thread_it_showed_when_asked() {
        let (mut state, _) = state();
        let window = state.panels.add();
        state.panels.follow(window, Some("bo".into()));
        let asked = Origin::of(&state, window);
        state.panels.follow(window, Some("hc".into()));
        assert_eq!(
            (asked.window, asked.thread.as_deref()),
            (window, Some("bo"))
        );
        assert_eq!(Origin::of(&state, Follower::MAIN).thread, None);
    }
}
