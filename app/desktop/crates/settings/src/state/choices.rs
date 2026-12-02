use std::sync::Arc;

use crate::schema::ChoiceSource;
use crate::schema::Control;
use crate::schema::Row;
use crate::state::State;
use crate::values::Choice;

impl State {
    pub fn choices(
        &self,
        row: &Row,
    ) -> Arc<[Choice]> {
        let (Control::Select { source, .. } | Control::Segmented { source }) = &row.control else {
            return Arc::default();
        };
        match source {
            ChoiceSource::Fixed(choices) => Arc::clone(choices),
            ChoiceSource::Provided(name) => {
                self.choices.get(name).map_or_else(Arc::default, Arc::clone)
            },
        }
    }

    pub fn selected_index(
        &self,
        row: &Row,
    ) -> Option<usize> {
        let stored = self.document.value(&row.key)?.as_text()?;
        self.choices(row)
            .iter()
            .position(|choice| choice.value == stored)
    }
}

#[cfg(test)]
mod tests {
    use chord::Primary;

    use crate::schema::{Control, ControlWidth, Row};
    use crate::state::State;
    use crate::state::test_support::schema;
    use crate::values::{Choice, Snapshot, Values};

    const FAMILIES: usize = 800;

    fn font_row() -> Row {
        Row::new(
            "uiFontFamily",
            "UI Font Family",
            Control::provided_select("fonts", ControlWidth::Text),
        )
    }

    fn with_families() -> State {
        let families = (0..FAMILIES)
            .map(|at| Choice::new(format!("Family {at}"), format!("Family {at}")))
            .collect();
        let snapshot = Snapshot::new(Values::default()).with_choices("fonts", families);
        State::new(schema(), snapshot, None, Primary::Control)
    }

    #[test]
    fn a_provided_list_is_read_in_place_not_copied_per_read() {
        let state = with_families();
        let font = font_row();
        let first = state.choices(&font);
        let second = state.choices(&font);
        assert_eq!(first.len(), FAMILIES);
        assert!(std::ptr::eq(first.as_ptr(), second.as_ptr()));
    }

    #[test]
    fn a_provided_list_still_selects_and_chooses_by_index() {
        let mut state = with_families();
        let font = font_row();
        assert_eq!(state.selected_index(&font), None);
        state.choose(&font, 500);
        assert_eq!(state.selected_index(&font), Some(500));
        assert_eq!(
            state.choices(&font).get(500).map(Choice::value),
            Some("Family 500")
        );
        assert_eq!(state.choose(&font, FAMILIES), None);
    }
}
