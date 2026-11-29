use crate::strip_metrics::{
    BODY_INSET, END_PADDING, LEAD_TOGGLE_GAP, LIGHTS_PADDING, SIDEBAR_END_PADDING, TABS_TAIL,
    TOGGLE_SIZE, TRAIL_TOGGLE_GAP,
};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum SidebarState {
    #[default]
    Open,
    OpenRight,
    ClosedLeft,
    ClosedRight,
}

impl SidebarState {
    pub(crate) fn padding(self) -> (f32, f32) {
        match self {
            Self::Open => (-BODY_INSET, END_PADDING),
            Self::ClosedLeft => (LIGHTS_PADDING, END_PADDING),
            Self::OpenRight => (LIGHTS_PADDING, -(BODY_INSET + TABS_TAIL)),
            Self::ClosedRight => (LIGHTS_PADDING, SIDEBAR_END_PADDING),
        }
    }

    pub(crate) fn right_aligned(self) -> bool {
        matches!(self, Self::OpenRight | Self::ClosedRight)
    }

    pub(crate) fn flush_index(
        self,
        tabs: usize,
    ) -> Option<usize> {
        match self {
            Self::Open => (tabs > 0).then_some(0),
            Self::OpenRight => tabs.checked_sub(1),
            Self::ClosedLeft | Self::ClosedRight => None,
        }
    }

    pub(crate) fn toggle_widths(self) -> (f32, f32) {
        match self {
            Self::Open | Self::OpenRight => (0.0, 0.0),
            Self::ClosedLeft => (TOGGLE_SIZE + LEAD_TOGGLE_GAP, 0.0),
            Self::ClosedRight => (0.0, TOGGLE_SIZE + TRAIL_TOGGLE_GAP),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_strip_pads_and_makes_room_for_the_toggle_by_where_the_sidebar_is() {
        let lights = LIGHTS_PADDING;
        let cases = [
            (SidebarState::Open, (-3.0, 8.0), (0.0, 0.0)),
            (SidebarState::ClosedLeft, (lights, 8.0), (42.0, 0.0)),
            (SidebarState::OpenRight, (lights, -9.0), (0.0, 0.0)),
            (SidebarState::ClosedRight, (lights, 20.0), (0.0, 34.0)),
        ];
        for (state, padding, toggle) in cases {
            assert_eq!(
                (state.padding(), state.toggle_widths()),
                (padding, toggle),
                "{state:?}"
            );
        }
    }
}
