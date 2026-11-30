#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
#[non_exhaustive]
pub(crate) enum Screen {
    Welcome,
    SystemCheck,
    AddSpace,
    PickColors,
}

impl Screen {
    #[must_use]
    pub(crate) fn next(self) -> Self {
        match self {
            Self::Welcome => Self::SystemCheck,
            Self::SystemCheck => Self::AddSpace,
            Self::AddSpace | Self::PickColors => Self::PickColors,
        }
    }

    #[must_use]
    pub(crate) fn previous(self) -> Self {
        match self {
            Self::PickColors => Self::AddSpace,
            Self::AddSpace => Self::SystemCheck,
            Self::Welcome | Self::SystemCheck => self,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn continuing_walks_to_the_colours_and_back_returns_one_step() {
        const CASES: &[(Screen, Screen, Screen)] = &[
            (Screen::Welcome, Screen::SystemCheck, Screen::Welcome),
            (Screen::SystemCheck, Screen::AddSpace, Screen::SystemCheck),
            (Screen::AddSpace, Screen::PickColors, Screen::SystemCheck),
            (Screen::PickColors, Screen::PickColors, Screen::AddSpace),
        ];
        for &(from, next, previous) in CASES {
            assert_eq!((from.next(), from.previous()), (next, previous), "{from:?}");
        }
    }
}
