use std::sync::Arc;

use crate::schema::ChoiceSource;
use crate::schema::Control;
use crate::schema::Row;
use crate::state::State;
use crate::values::Choice;

impl State {
    pub fn row_visible(
        &self,
        row: &Row,
    ) -> bool {
        self.visibility.row(row)
    }

    pub fn block_visible(
        &self,
        index: usize,
    ) -> bool {
        self.visibility.block(self.navigation.active(), index)
    }

    pub fn description<'a>(
        &self,
        row: &'a Row,
    ) -> Option<&'a str> {
        if self.issue(row).is_some() {
            return row
                .invalid_description
                .as_deref()
                .or(row.description.as_deref());
        }
        if let Control::Button(spec) = &row.control
            && !self.button_enabled(spec)
        {
            return spec.disabled_note.as_deref().or(row.description.as_deref());
        }
        let worded = row
            .worded
            .as_ref()
            .filter(|(rule, _)| rule.holds(&self.scope()));
        worded.map_or(row.description.as_deref(), |(_, text)| Some(text.as_str()))
    }

    pub fn row_enabled(
        &self,
        row: &Row,
    ) -> bool {
        let unread = row.is_host_stored() && self.document.values().get(&row.key).is_none();
        let frozen = row.frozen.as_ref();
        !unread && frozen.is_none_or(|rule| !rule.holds(&self.scope()))
    }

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

    use crate::schema::{Condition, Control, ControlWidth, PageId, Row};
    use crate::state::State;
    use crate::state::test_support::{custom_row, engine_row, schema, state, write};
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

    #[test]
    fn a_frozen_row_says_why_and_takes_no_typing_while_its_condition_holds() {
        let picked = || Condition::equals("engine", "duckduckgo");
        let frozen = custom_row()
            .describe_while((picked(), "Pick Custom to change it."))
            .frozen_while(picked());
        let mut state = state();
        assert!(!state.row_enabled(&frozen), "frozen");
        assert_eq!(
            state.description(&frozen),
            Some("Pick Custom to change it.")
        );
        state.edit(&frozen, "https://a.example/?q=%s");
        assert_eq!(state.commit(&frozen), None, "the typing was refused");
        state.choose(&engine_row(), 1);
        assert!(state.row_enabled(&frozen), "free again");
        assert_eq!(state.description(&frozen), Some("Search address"));
    }

    #[test]
    fn selects_store_the_option_value_and_reveal_dependent_rows() {
        let mut state = state();
        let (engine, custom) = (engine_row(), custom_row());
        state.select_page(&PageId::from("browser"));
        assert_eq!(state.selected_index(&engine), Some(0));
        assert!(
            !state.row_visible(&custom),
            "the custom URL row waits for the custom engine"
        );
        assert_eq!(state.choose(&engine, 1), Some(write("engine", "custom")));
        assert_eq!(state.selected_index(&engine), Some(1));
        assert!(state.row_visible(&custom));
        assert_eq!(
            state.choose(&engine, 9),
            None,
            "an index past the options does nothing"
        );
    }
}
