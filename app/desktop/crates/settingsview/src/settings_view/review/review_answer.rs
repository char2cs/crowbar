use ui::AlertRequest;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(in crate::settings_view) enum ReviewAnswer {
    Go,
    NotNow,
}

impl ReviewAnswer {
    pub(in crate::settings_view) fn of(pressed: Option<usize>) -> Self {
        match pressed {
            Some(AlertRequest::GO) => Self::Go,
            _ => Self::NotNow,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_go_button_goes_ahead() {
        let cases = [
            (Some(AlertRequest::GO), ReviewAnswer::Go),
            (Some(0), ReviewAnswer::NotNow),
            (None, ReviewAnswer::NotNow),
        ];
        for (pressed, answer) in cases {
            assert_eq!(ReviewAnswer::of(pressed), answer);
        }
    }
}
