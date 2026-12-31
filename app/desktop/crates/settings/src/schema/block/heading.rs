use crate::schema::Need;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Heading {
    pub(crate) description: String,
    pub(crate) need: Option<Need>,
}

impl Heading {
    #[must_use]
    pub fn description(&self) -> &str {
        &self.description
    }

    pub(crate) fn new(description: impl Into<String>) -> Self {
        Self {
            description: description.into(),
            need: None,
        }
    }

    #[must_use]
    pub(crate) fn needing(
        mut self,
        need: Need,
    ) -> Self {
        self.need = Some(need);
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn keeps_its_description() {
        let heading = Heading::new("Add another machine.");
        assert_eq!(heading.description(), "Add another machine.");
    }
}
