use ui::AlertRequest;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(in crate::settings_view) enum ReviewAnswer {
    TurnOn,
    NotNow,
}

impl ReviewAnswer {
    pub(in crate::settings_view) fn of(pressed: Option<usize>) -> Self {
        match pressed {
            Some(AlertRequest::GO) => Self::TurnOn,
            _ => Self::NotNow,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_go_button_turns_the_extension_on() {
        let cases = [
            (Some(AlertRequest::GO), ReviewAnswer::TurnOn),
            (Some(0), ReviewAnswer::NotNow),
            (None, ReviewAnswer::NotNow),
        ];
        for (pressed, answer) in cases {
            assert_eq!(ReviewAnswer::of(pressed), answer);
        }
    }
}
