mod column;

pub use column::Column;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ListBlock {
    source: String,
    title: Option<String>,
    empty: Option<String>,
    loading: Option<String>,
    failed: Option<String>,
    columns: Vec<Column>,
}

impl ListBlock {
    #[must_use]
    pub fn title(&self) -> Option<&str> {
        self.title.as_deref()
    }

    #[must_use]
    pub fn source(&self) -> &str {
        &self.source
    }

    #[must_use]
    pub fn loading(&self) -> Option<&str> {
        self.loading.as_deref()
    }

    #[must_use]
    pub fn failed(&self) -> Option<&str> {
        self.failed.as_deref()
    }

    #[must_use]
    pub fn empty(&self) -> Option<&str> {
        self.empty.as_deref()
    }

    #[must_use]
    pub fn columns(&self) -> &[Column] {
        &self.columns
    }

    pub(crate) fn new(
        source: impl Into<String>,
        empty: impl Into<String>,
    ) -> Self {
        Self {
            empty: Some(empty.into()),
            ..Self::quiet(source).states("Loading...", "Could not load this list.")
        }
    }

    pub(crate) fn quiet(source: impl Into<String>) -> Self {
        Self {
            source: source.into(),
            title: None,
            empty: None,
            loading: None,
            failed: None,
            columns: Vec::new(),
        }
    }

    #[must_use]
    pub(crate) fn titled(
        mut self,
        title: impl Into<String>,
    ) -> Self {
        self.title = Some(title.into());
        self
    }

    #[must_use]
    pub(crate) fn column(
        mut self,
        column: Column,
    ) -> Self {
        self.columns.push(column);
        self
    }

    #[must_use]
    pub(crate) fn states(
        mut self,
        loading: impl Into<String>,
        failed: impl Into<String>,
    ) -> Self {
        self.loading = Some(loading.into());
        self.failed = Some(failed.into());
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn builders_override_the_defaults() {
        let list = ListBlock::new("agents", "No agents available.")
            .titled("Paired devices")
            .column(Column::new("mcp", "Tools"))
            .column(Column::new("enabled", "Enabled"))
            .states("Loading agents...", "Could not load agents.");
        assert_eq!(list.source(), "agents");
        assert_eq!(list.title(), Some("Paired devices"));
        assert_eq!(list.empty(), Some("No agents available."));
        let flags: Vec<&str> = list.columns().iter().map(Column::flag).collect();
        assert_eq!(flags, ["mcp", "enabled"]);
        assert_eq!(
            (list.loading(), list.failed()),
            (Some("Loading agents..."), Some("Could not load agents."))
        );
    }

    #[test]
    fn a_quiet_list_says_nothing_until_it_is_given_words() {
        let quiet = ListBlock::quiet("notices");
        assert_eq!(
            (quiet.empty(), quiet.loading(), quiet.failed()),
            (None, None, None)
        );
        assert_eq!(quiet.columns(), []);
        let spoken = quiet.states("Loading", "Failed");
        assert_eq!(
            (spoken.empty(), spoken.loading(), spoken.failed()),
            (None, Some("Loading"), Some("Failed"))
        );
    }
}
