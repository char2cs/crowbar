#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Column {
    flag: String,
    label: String,
}

impl Column {
    pub(crate) fn new(
        flag: impl Into<String>,
        label: impl Into<String>,
    ) -> Self {
        Self {
            flag: flag.into(),
            label: label.into(),
        }
    }

    #[must_use]
    pub fn flag(&self) -> &str {
        &self.flag
    }

    #[must_use]
    pub fn label(&self) -> &str {
        &self.label
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_column_names_the_flag_it_holds_and_its_heading() {
        let column = Column::new("mcp", "Tools");
        assert_eq!((column.flag(), column.label()), ("mcp", "Tools"));
    }
}
