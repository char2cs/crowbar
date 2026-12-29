use crate::state::records::Line;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Fact {
    label: String,
    value: Line,
    notes: Vec<Line>,
}

impl Fact {
    pub fn new(
        label: impl Into<String>,
        value: Line,
    ) -> Self {
        Self {
            label: label.into(),
            value,
            notes: Vec::new(),
        }
    }

    #[must_use]
    pub fn note(
        mut self,
        note: Line,
    ) -> Self {
        self.notes.push(note);
        self
    }

    #[must_use]
    pub fn label(&self) -> &str {
        &self.label
    }

    #[must_use]
    pub fn value(&self) -> &Line {
        &self.value
    }

    #[must_use]
    pub fn notes(&self) -> &[Line] {
        &self.notes
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_fact_keeps_its_label_its_value_and_the_notes_under_it() {
        let fact = Fact::new("GitLab CLI", Line::plain("Not installed"))
            .note(Line::plain("Optional."))
            .note(Line::plain("Adds features."));
        assert_eq!(fact.label(), "GitLab CLI");
        assert_eq!(fact.value().text(), "Not installed");
        let notes: Vec<&str> = fact.notes().iter().map(Line::text).collect();
        assert_eq!(notes, ["Optional.", "Adds features."]);
    }
}
