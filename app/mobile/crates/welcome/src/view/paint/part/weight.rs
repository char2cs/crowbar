#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Weight {
    Main,
    Quiet,
    Off,
    Waiting,
}

impl Weight {
    pub(crate) fn takes_presses(self) -> bool {
        matches!(self, Self::Main | Self::Quiet)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_button_that_waits_or_is_off_takes_no_presses() {
        const CASES: [(Weight, bool); 4] = [
            (Weight::Main, true),
            (Weight::Quiet, true),
            (Weight::Off, false),
            (Weight::Waiting, false),
        ];
        for (weight, wanted) in CASES {
            assert_eq!(weight.takes_presses(), wanted, "{weight:?}");
        }
    }
}
