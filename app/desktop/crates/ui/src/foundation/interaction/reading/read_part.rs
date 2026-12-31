use gpui::{Bounds, Pixels, SharedString};

use crate::foundation::interaction::reading::part_role::PartRole;
use crate::foundation::interaction::reading::part_state::PartState;

#[derive(Debug, Clone, PartialEq)]
pub struct ReadPart {
    pub id: SharedString,
    pub label: SharedString,
    pub role: PartRole,
    pub value: Option<SharedString>,
    pub states: Vec<PartState>,
    pub frame: Bounds<Pixels>,
}

impl ReadPart {
    #[must_use]
    pub fn new(
        id: impl Into<SharedString>,
        label: impl Into<SharedString>,
        role: PartRole,
    ) -> Self {
        Self {
            id: id.into(),
            label: label.into(),
            role,
            value: None,
            states: Vec::new(),
            frame: Bounds::default(),
        }
    }

    #[must_use]
    pub fn button(
        id: impl Into<SharedString>,
        label: impl Into<SharedString>,
    ) -> Self {
        Self::new(id, label, PartRole::Button)
    }

    #[must_use]
    pub fn valued(
        self,
        value: Option<impl Into<SharedString>>,
    ) -> Self {
        Self {
            value: value.map(Into::into),
            ..self
        }
    }

    #[must_use]
    pub fn in_state(
        mut self,
        state: Option<PartState>,
    ) -> Self {
        self.states.extend(state);
        self
    }

    #[must_use]
    pub fn at(
        self,
        frame: Bounds<Pixels>,
    ) -> Self {
        Self { frame, ..self }
    }

    #[must_use]
    pub fn is(
        &self,
        state: PartState,
    ) -> bool {
        self.states.contains(&state)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    #[test]
    fn a_part_tells_what_it_is_what_it_holds_and_how_it_stands() {
        let frame = Bounds::new(point(px(8.0), px(0.0)), size(px(300.0), px(40.0)));
        let plain = ReadPart::button("sync", "Sync").valued(None::<String>);
        assert_eq!((plain.role, plain.value.as_ref()), (PartRole::Button, None));
        assert!(!plain.is(PartState::Selected) && !plain.is(PartState::Disabled));
        let part = plain
            .valued(Some("Working"))
            .in_state(None)
            .in_state(Some(PartState::Disabled))
            .at(frame);
        assert_eq!(
            (part.value.as_deref(), part.frame),
            (Some("Working"), frame)
        );
        assert!(!part.is(PartState::Selected) && part.is(PartState::Disabled));
    }
}
