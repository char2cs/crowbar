#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Slot {
    Plain,
    Shown,
    Hidden,
    Absent,
}

impl Slot {
    pub(crate) fn section(self) -> Option<Self> {
        matches!(self, Self::Shown | Self::Hidden).then_some(self)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_sections_report_themselves() {
        assert_eq!(Slot::Plain.section(), None);
        assert_eq!(Slot::Hidden.section(), Some(Slot::Hidden));
    }
}
