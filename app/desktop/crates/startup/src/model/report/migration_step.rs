#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MigrationStep {
    number: u32,
    name: String,
    index: u32,
    total: u32,
}

impl MigrationStep {
    pub fn new(
        number: u32,
        name: impl Into<String>,
        index: u32,
        total: u32,
    ) -> Self {
        Self {
            number,
            name: name.into(),
            index,
            total,
        }
    }

    pub(crate) fn number(&self) -> u32 {
        self.number
    }

    pub(crate) fn name(&self) -> &str {
        &self.name
    }

    pub(crate) fn index(&self) -> u32 {
        self.index
    }

    pub(crate) fn total(&self) -> u32 {
        self.total
    }

    pub(crate) fn label(&self) -> String {
        format!("Step {} of {}: {}", self.index, self.total, self.name)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_its_name_and_place() {
        let step = MigrationStep::new(6, "Rebuild index", 2, 5);
        let read = (step.number(), step.name(), step.index(), step.total());
        assert_eq!(read, (6, "Rebuild index", 2, 5));
    }

    #[test]
    fn label_reads_like_the_upgrade_toast() {
        let step = MigrationStep::new(6, "Rebuild index", 2, 5);
        assert_eq!(step.label(), "Step 2 of 5: Rebuild index");
    }
}
