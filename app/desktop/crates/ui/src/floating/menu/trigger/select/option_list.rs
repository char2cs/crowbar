use gpui::SharedString;

pub trait OptionList {
    fn count(&self) -> usize;

    fn label(
        &self,
        index: usize,
    ) -> Option<SharedString>;
}

impl OptionList for Vec<SharedString> {
    fn count(&self) -> usize {
        self.len()
    }

    fn label(
        &self,
        index: usize,
    ) -> Option<SharedString> {
        self.get(index).cloned()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_list_of_labels_counts_them_and_reads_each_by_position() {
        let options: Vec<SharedString> = vec!["System".into(), "Dark".into()];
        assert_eq!(options.count(), 2);
        assert_eq!(options.label(1), Some("Dark".into()));
        assert_eq!(options.label(2), None);
    }
}
