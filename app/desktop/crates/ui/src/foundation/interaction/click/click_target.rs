pub trait ClickTarget: Sized {
    #[must_use]
    fn click_target(self) -> Self;
}

#[cfg(feature = "automation")]
impl<E: gpui::InteractiveElement + gpui::ParentElement> ClickTarget for E {
    fn click_target(mut self) -> Self {
        match self.interactivity().element_id.clone() {
            Some(id) => self.child(crate::foundation::ClickTargets::tracker(&id)),
            None => self,
        }
    }
}

#[cfg(not(feature = "automation"))]
impl<E> ClickTarget for E {
    fn click_target(self) -> Self {
        self
    }
}

#[cfg(test)]
mod tests {
    #[cfg(feature = "automation")]
    #[gpui::test]
    fn only_an_element_with_an_id_is_registered(cx: &mut gpui::TestAppContext) {
        use gpui::{InteractiveElement as _, ParentElement as _, Styled as _, div, px};

        use super::ClickTarget as _;
        use crate::foundation::ClickTargets;
        use crate::testing::test_support::probe::open;

        let cx = open(cx, |_, _| {
            div()
                .flex()
                .child(div().id("named").size(px(20.0)).click_target())
                .child(div().size(px(20.0)).click_target())
        });
        let found = cx.update(|window, cx| ClickTargets::find("named", window, cx));
        assert!(found.is_some());
        let anonymous = cx.update(|window, cx| ClickTargets::find("", window, cx));
        assert_eq!(anonymous, None);
    }
}
