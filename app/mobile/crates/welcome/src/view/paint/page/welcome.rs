pub(crate) mod letters;
pub(crate) mod measures;

use std::time::Duration;

use gpui::{AnyElement, Div, IntoElement as _, ParentElement as _, Styled as _, div, px};
use sheet::ElementRole;
use ui::{LetterPose, Wordmark};

use crate::view::paint::drawing::Drawing;
use crate::view::paint::page::welcome::letters::{LINES, leaving, line, words_pose};
use crate::view::paint::page::welcome::measures::Measures;
use crate::view::paint::part::sights::element;

const ON_PHONE: &str = "Crowbar runs on your computer. This phone connects to it.";
const ON_PAD: &str = "Crowbar runs on your computer. This iPad connects to it.";
const WORDS_WIDTH: f32 = 320.0;

pub(crate) fn welcome(drawing: &Drawing<'_>) -> AnyElement {
    let easel = drawing.easel;
    let measures = Measures::of(easel.layout.shape);
    let posed = |content: Div, pose: fn(Duration) -> LetterPose, index: usize| {
        let pose = easel.entrance.map_or(LetterPose::REST, pose);
        let pose = leaving(pose, drawing.scene.distance, index);
        let whole = div().relative().top(px(pose.offset_y));
        whole.opacity(pose.alpha).child(content)
    };
    let words = drawing.words(runs_on(drawing)).max_w(px(WORDS_WIDTH));
    let last = LINES.concat().len() + 1;
    let (left, top, width) = easel.layout.at(|blocks| blocks.welcome);
    div()
        .absolute()
        .left(px(left))
        .top(px(top))
        .w(px(width))
        .child(posed(mark(measures, drawing), LetterPose::mark, 0))
        .child(heading(measures, drawing))
        .child(posed(words, words_pose, last))
        .into_any_element()
}

fn runs_on(drawing: &Drawing<'_>) -> &'static str {
    if drawing.easel.layout.is_phone() {
        return ON_PHONE;
    }
    ON_PAD
}

fn mark(
    measures: &Measures,
    drawing: &Drawing<'_>,
) -> Div {
    let mark = Wordmark::new(px(measures.mark)).color(drawing.look.mark);
    let mark = div().relative().w(px(measures.mark)).child(mark);
    drawing.noted(mark, element("mark", "Crowbar", ElementRole::Image))
}

fn heading(
    measures: &Measures,
    drawing: &Drawing<'_>,
) -> Div {
    let ((above, below), (size, height)) = (measures.margins, measures.letters);
    let entrance = drawing.easel.entrance;
    let lines = (0..LINES.len()).map(|at| line(at, drawing.scene.distance, entrance));
    let heading = div()
        .relative()
        .mt(px(above))
        .mb(px(below))
        .flex()
        .flex_col()
        .font_family(drawing.look.heading)
        .text_size(px(size))
        .line_height(px(height))
        .children(lines);
    let told = element("title", LINES.join(" "), ElementRole::Heading);
    drawing.noted(heading, told)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::view::test_support::opened::{Device, Opened, PHONE, UPRIGHT, WIDE};

    #[gpui::test]
    fn it_names_the_device_one_holds(cx: &mut TestAppContext) {
        const CASES: [(Device, &str); 3] = [
            (PHONE, "This phone"),
            (WIDE, "This iPad"),
            (UPRIGHT, "This iPad"),
        ];
        let mut opened = Opened::first(cx);
        for (device, wanted) in CASES {
            opened.resize(device);
            let note = opened.label_of("note");
            assert!(note.contains(wanted), "{note}");
            assert_eq!(
                opened.label_of("title"),
                "The IDE where agents do the heavy lifting."
            );
        }
    }
}
