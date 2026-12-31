use ui::{ButtonSize, TextInputStyle};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum BarForm {
    Pointer,
    Touch,
}

impl BarForm {
    pub(crate) const fn button(self) -> ButtonSize {
        match self {
            Self::Pointer => ButtonSize::Sm,
            Self::Touch => ButtonSize::Xl,
        }
    }

    pub(crate) const fn field(self) -> TextInputStyle {
        match self {
            Self::Pointer => TextInputStyle::Compact,
            Self::Touch => TextInputStyle::Touch,
        }
    }

    pub(crate) const fn picks(self) -> bool {
        matches!(self, Self::Pointer)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_finger_gets_bigger_parts_than_a_pointer() {
        let (pointer, touch) = (BarForm::Pointer, BarForm::Touch);
        assert!(touch.button().height() > pointer.button().height());
        assert!(touch.field().height() > pointer.field().height());
    }
}
