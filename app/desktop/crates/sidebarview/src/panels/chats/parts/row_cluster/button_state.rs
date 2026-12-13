#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(super) enum ButtonState {
    Live,
    Inert,
}

impl ButtonState {
    pub(super) fn of(live: Option<&String>) -> Self {
        match live {
            None => Self::Live,
            Some(_) => Self::Inert,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_reason_makes_a_button_inert() {
        assert_eq!(ButtonState::of(None), ButtonState::Live);
        assert_eq!(ButtonState::of(Some(&"off".to_owned())), ButtonState::Inert);
    }
}
