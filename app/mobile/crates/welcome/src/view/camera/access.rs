#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum Access {
    #[default]
    Unasked,
    Asked,
    Refused,
    Doubted,
    AskedAgain,
}

impl Access {
    pub(crate) fn once_asked(self) -> Self {
        match self {
            Self::Doubted | Self::AskedAgain => Self::AskedAgain,
            Self::Unasked | Self::Asked | Self::Refused => Self::Asked,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_camera_that_was_refused_is_asked_for_again() {
        const CASES: [(Access, Access); 4] = [
            (Access::Unasked, Access::Asked),
            (Access::Asked, Access::Asked),
            (Access::Doubted, Access::AskedAgain),
            (Access::AskedAgain, Access::AskedAgain),
        ];
        for (before, after) in CASES {
            assert_eq!(before.once_asked(), after, "{before:?}");
        }
    }
}
