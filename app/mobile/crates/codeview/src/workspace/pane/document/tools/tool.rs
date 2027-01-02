use sheet::{Entry, Icon, Role};
use ui::IconName;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Tool {
    Find,
    Line,
    Preview,
    Rich,
}

impl Tool {
    const ALL: [Self; 4] = [Self::Find, Self::Line, Self::Preview, Self::Rich];

    pub(crate) fn of_id(id: &str) -> Option<Self> {
        Self::ALL.into_iter().find(|tool| tool.id() == id)
    }

    pub(crate) const fn id(self) -> &'static str {
        match self {
            Self::Find => "find-in-file",
            Self::Line => "go-to-line",
            Self::Preview => "preview-file",
            Self::Rich => "rich-editor",
        }
    }

    pub(crate) const fn title(self) -> &'static str {
        match self {
            Self::Find => "Find in File",
            Self::Line => "Go to Line…",
            Self::Preview => "Preview",
            Self::Rich => "View Rich Editor",
        }
    }

    const fn icon(self) -> IconName {
        match self {
            Self::Find => IconName::MagnifyingGlass,
            Self::Line => IconName::ArrowElbowDownRight,
            Self::Preview => IconName::Eye,
            Self::Rich => IconName::PencilSimple,
        }
    }

    pub(crate) fn entry(
        self,
        detail: Option<String>,
    ) -> Entry {
        Entry {
            id: self.id().to_owned(),
            title: self.title().to_owned(),
            detail,
            icon: Some(Icon::of(self.icon())),
            role: Role::Plain,
            enabled: true,
            groups: Vec::new(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_tool_is_found_by_its_own_entry() {
        for tool in Tool::ALL {
            assert_eq!(Tool::of_id(&tool.entry(None).id), Some(tool));
        }
        assert_eq!(Tool::of_id("elsewhere"), None);
    }
}
