use std::sync::Arc;

use gpui::SharedString;
use settings::Choice;
use ui::OptionList;

pub(super) struct ChoiceLabels(pub(super) Arc<[Choice]>);

impl OptionList for ChoiceLabels {
    fn count(&self) -> usize {
        self.0.len()
    }

    fn label(
        &self,
        index: usize,
    ) -> Option<SharedString> {
        self.0
            .get(index)
            .map(|choice| SharedString::from(choice.label().to_owned()))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn labels_follow_the_choices_and_stop_at_the_end() {
        let labels = ChoiceLabels(Arc::from([
            Choice::new("a", "Alpha"),
            Choice::new("b", "Beta"),
        ]));
        assert_eq!(labels.count(), 2);
        assert_eq!(labels.label(1), Some(SharedString::from("Beta")));
        assert_eq!(labels.label(2), None);
    }
}
