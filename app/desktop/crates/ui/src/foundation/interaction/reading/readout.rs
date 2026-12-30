use gpui::{App, Global, Window};

use crate::foundation::interaction::reading::read_part::ReadPart;

#[derive(Debug, Default)]
pub struct Readout {
    found: Vec<ReadPart>,
}

impl Global for Readout {}

impl Readout {
    pub fn of(
        window: &mut Window,
        cx: &mut App,
    ) -> Vec<ReadPart> {
        cx.set_global(Self::default());
        window.refresh();
        window.draw(cx).clear(cx);
        cx.remove_global::<Self>().found
    }

    pub(crate) fn is_asked(cx: &App) -> bool {
        cx.has_global::<Self>()
    }

    pub(crate) fn add(
        part: ReadPart,
        cx: &mut App,
    ) {
        if Self::is_asked(cx) && !part.frame.is_empty() {
            cx.global_mut::<Self>().found.push(part);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Styled as _, TestAppContext, div, px};

    use super::*;
    use crate::foundation::interaction::reading::part_role::PartRole;
    use crate::foundation::interaction::reading::readable::Readable as _;
    use crate::testing::test_support::probe::open;

    #[gpui::test]
    fn what_stands_on_the_screen_is_read_only_when_someone_asks(cx: &mut TestAppContext) {
        let cx = open(cx, |_, cx| {
            let part = ("add".into(), "Add host".into(), PartRole::Button);
            div().size(px(44.0)).readable(part, cx)
        });
        assert!(!cx.update(|_, cx| Readout::is_asked(cx)), "nobody asks");
        let found = cx.update(Readout::of);
        let [button] = found.as_slice() else {
            panic!("one part: {found:?}");
        };
        assert_eq!((&*button.id, &*button.label), ("add", "Add host"));
        assert_eq!(button.frame.size.width, px(44.0));
        assert_eq!(cx.update(Readout::of).len(), 1, "read anew each time");
    }
}
