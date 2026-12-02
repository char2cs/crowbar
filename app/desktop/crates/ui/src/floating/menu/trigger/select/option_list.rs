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
