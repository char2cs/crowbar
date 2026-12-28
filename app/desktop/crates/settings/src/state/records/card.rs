use crate::state::records::Fact;
use crate::state::records::Line;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Card {
    title: String,
    facts: Vec<Fact>,
    lines: Vec<Line>,
}

impl Card {
    pub fn new(title: impl Into<String>) -> Self {
        Self {
            title: title.into(),
            facts: Vec::new(),
            lines: Vec::new(),
        }
    }

    #[must_use]
    pub fn fact(
        mut self,
        fact: Fact,
    ) -> Self {
        self.facts.push(fact);
        self
    }

    #[must_use]
    pub fn line(
        mut self,
        line: Line,
    ) -> Self {
        self.lines.push(line);
        self
    }

    #[must_use]
    pub fn title(&self) -> &str {
        &self.title
    }

    #[must_use]
    pub fn facts(&self) -> &[Fact] {
        &self.facts
    }

    #[must_use]
    pub fn lines(&self) -> &[Line] {
        &self.lines
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn facts_and_lines_append_in_order() {
        let card = Card::new("Activity")
            .fact(Fact::new("State", Line::plain("Running")))
            .fact(Fact::new("Agent tools", Line::plain("8")))
            .line(Line::plain("2 repositories"));
        let labels: Vec<&str> = card.facts().iter().map(Fact::label).collect();
        assert_eq!(card.title(), "Activity");
        assert_eq!(labels, ["State", "Agent tools"]);
        assert_eq!(card.lines(), [Line::plain("2 repositories")]);
    }
}
