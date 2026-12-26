use gpui::{Context, EventEmitter};
use gpui_kit::base::input::Rope;

pub(crate) struct SharedText {
    text: Rope,
    revision: u64,
}

impl SharedText {
    pub(crate) fn new(text: &str) -> Self {
        Self {
            text: Rope::from(text),
            revision: 0,
        }
    }

    pub(crate) const fn text(&self) -> &Rope {
        &self.text
    }

    pub(crate) const fn revision(&self) -> u64 {
        self.revision
    }

    pub(crate) fn set(
        &mut self,
        text: Rope,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        if self.text == text {
            return false;
        }
        self.text = text;
        self.revision = self.revision.wrapping_add(1);
        cx.emit(self.text.clone());
        true
    }
}

impl EventEmitter<Rope> for SharedText {}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext};

    use super::*;

    #[gpui::test]
    fn only_a_change_of_text_is_announced_and_counted(cx: &mut TestAppContext) {
        let shared = cx.new(|_| SharedText::new("a"));
        let heard = std::rc::Rc::new(std::cell::Cell::new(0));
        let count = std::rc::Rc::clone(&heard);
        cx.update(|cx| {
            cx.subscribe(&shared, move |_, _: &Rope, _| count.set(count.get() + 1))
                .detach();
        });
        for text in ["a", "b", "b"] {
            shared.update(cx, |shared, cx| shared.set(Rope::from(text), cx));
        }
        cx.run_until_parked();
        let revision = shared.read_with(cx, |shared, _| shared.revision());
        assert_eq!((heard.get(), revision), (1, 1));
    }
}
