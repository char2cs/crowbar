use gpui::{AnyElement, FontWeight, InteractiveElement, IntoElement, ParentElement, Styled, div};

use crate::look::Look;
use crate::view::View;
use crate::view::draw::heading;
use crate::view::draw::working::wave::wave;

pub(super) const HEAD: f32 = 28.0;
pub(super) const WORKING: &str = "Working";
const WAVE_GAP: f32 = 9.0;
const LABEL: f32 = 13.0;
const LABEL_LINE: f32 = 20.0;
const SIDE: f32 = 16.0;

impl View {
    pub(super) fn working_head(
        &self,
        share: f32,
        look: &Look,
    ) -> AnyElement {
        let label = div()
            .text_size(Look::size(LABEL))
            .line_height(look.points(LABEL_LINE))
            .font_weight(FontWeight::MEDIUM)
            .text_color(look.quiet())
            .debug_selector(|| "working-word".into())
            .child(WORKING);
        let head = div()
            .relative()
            .h(look.points(HEAD * share))
            .opacity(share)
            .overflow_hidden()
            .mx(look.points(SIDE))
            .gap(look.points(WAVE_GAP))
            .flex()
            .items_center()
            .child(wave(look))
            .child(label)
            .child(wave(look));
        let sight = heading(WORKING, "working".to_owned());
        self.sights.note(head, sight).into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::test_support::rows::{home, working};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn the_word_stands_in_the_middle_of_its_line(cx: &mut TestAppContext) {
        let rows = working(home(), &["dark"]);
        let mut screen = Screen::open(cx, Shell::new(vec![(project("here", "home"), rows)]));
        let word = screen.cx.debug_bounds("working-word").expect("the word");
        let head = screen.element("working").frame;
        assert_eq!(word.center().x, head.center().x);
        assert_eq!((head.left(), head.size.height), (px(16.0), px(28.0)));
    }
}
