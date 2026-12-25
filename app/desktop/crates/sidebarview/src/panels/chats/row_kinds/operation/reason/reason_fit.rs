use gpui::{App, Pixels};
use ui::Theme;

#[derive(Debug, Clone, Copy, Default, PartialEq)]
pub(crate) struct ReasonFit {
    pub(crate) width: f32,
    pub(crate) rem: Pixels,
    pub(crate) family: &'static str,
    pub(crate) ui_scale: f32,
}

impl ReasonFit {
    pub(crate) fn of(
        width: f32,
        cx: &App,
    ) -> Self {
        let theme = Theme::app(cx);
        Self {
            width,
            rem: theme.rem_size(),
            family: theme.ui_family(),
            ui_scale: theme.ui_scale(),
        }
    }

    pub(crate) fn same_face(
        &self,
        other: &Self,
    ) -> bool {
        let widened = Self {
            width: other.width,
            ..*self
        };
        widened == *other
    }
}

#[cfg(test)]
mod tests {
    use gpui::px;

    use super::*;

    #[test]
    fn another_width_keeps_the_face_and_another_size_does_not() {
        let held = ReasonFit {
            width: 250.0,
            rem: px(16.0),
            family: "a",
            ui_scale: 1.0,
        };
        let wider = ReasonFit {
            width: 294.0,
            ..held
        };
        let larger = ReasonFit {
            rem: px(24.0),
            ..held
        };
        assert!(held.same_face(&wider));
        assert!(!held.same_face(&larger));
    }
}
