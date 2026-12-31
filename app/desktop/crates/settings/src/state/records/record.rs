mod controls;
mod glyph;
mod line;
mod record_action;
mod record_command;
mod record_flag;
mod tone;

pub use line::Line;
pub use record_action::RecordAction;
pub use record_command::RecordCommand;
pub use record_flag::RecordFlag;
pub use tone::Tone;

use crate::schema::PageId;

#[derive(Debug, Clone, PartialEq)]
pub struct Record {
    pub(crate) id: String,
    pub(crate) title: String,
    pub(crate) icon: Option<String>,
    pub(crate) artwork: Option<String>,
    pub(crate) status: Option<Tone>,
    pub(crate) lines: Vec<Line>,
    pub(crate) tags: Vec<String>,
    pub(crate) flags: Vec<RecordFlag>,
    pub(crate) actions: Vec<RecordAction>,
    pub(crate) movable: bool,
    pub(crate) opens: Option<PageId>,
    pub(crate) held: Vec<RecordAction>,
    pub(crate) renamable: bool,
}

impl Record {
    pub fn new(
        id: impl Into<String>,
        title: impl Into<String>,
    ) -> Self {
        Self {
            id: id.into(),
            title: title.into(),
            icon: None,
            artwork: None,
            status: None,
            lines: Vec::new(),
            tags: Vec::new(),
            flags: Vec::new(),
            actions: Vec::new(),
            movable: false,
            opens: None,
            held: Vec::new(),
            renamable: false,
        }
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
    pub fn tag(
        mut self,
        tag: impl Into<String>,
    ) -> Self {
        self.tags.push(tag.into());
        self
    }

    #[must_use]
    pub fn tags(&self) -> &[String] {
        &self.tags
    }

    #[must_use]
    pub fn id(&self) -> &str {
        &self.id
    }

    #[must_use]
    pub fn title(&self) -> &str {
        &self.title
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
    fn detail_lines_and_tags_append_in_order() {
        let record = Record::new("claude", "Claude Code")
            .line(Line::plain("v2.1"))
            .line(Line::plain("~/.claude"))
            .tag("Default")
            .tag("Custom");
        assert_eq!((record.id(), record.title()), ("claude", "Claude Code"));
        let texts: Vec<&str> = record.lines().iter().map(Line::text).collect();
        assert_eq!(texts, ["v2.1", "~/.claude"]);
        assert_eq!(record.tags(), ["Default", "Custom"]);
    }
}
