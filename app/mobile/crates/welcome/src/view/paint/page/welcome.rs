pub(crate) mod letters;
pub(crate) mod measures;

use std::time::Duration;

use gpui::{Div, ParentElement as _, Styled as _, div, font, px};
use ui::{LetterPose, Wordmark};
use ui::{PartRole, ReadPart};

use crate::view::paint::drawing::{Drawing, Piece};
use crate::view::paint::page::welcome::letters::{LINES, leaving, line, words_pose};
use crate::view::paint::page::welcome::measures::Measures;

const ON_PHONE: &str = "Crowbar runs on your computer. This phone connects to it.";
const ON_PAD: &str = "Crowbar runs on your computer. This iPad connects to it.";
const WORDS_WIDTH: f32 = 320.0;

pub(crate) fn welcome(drawing: &Drawing<'_>) -> Piece {
    let easel = drawing.easel;
    let measures = Measures::of(easel.layout.shape);
    let posed = |content: Div, pose: fn(Duration) -> LetterPose, index: usize| {
        let pose = easel.entrance.map_or(LetterPose::REST, pose);
        let pose = leaving(pose, drawing.scene.distance, index);
        let whole = div().relative().top(px(pose.offset_y));
        whole.opacity(pose.alpha).child(content)
    };
    let words = drawing.words(runs_on(drawing));
    let words = words.max_w(px(WORDS_WIDTH * drawing.look.scale));
    let last = LINES.concat().len() + 1;
    let place = easel.layout.at(|blocks| blocks.welcome);
    let (_, _, width) = place;
    let drawn = div()
        .child(posed(mark(measures, drawing), LetterPose::mark, 0))
        .child(heading(measures, width, drawing))
        .child(posed(words, words_pose, last));
    (place, 0.0, drawn)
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
    drawing.noted(mark, ReadPart::new("mark", "Crowbar", PartRole::Image))
}

fn heading(
    measures: &Measures,
    room: f32,
    drawing: &Drawing<'_>,
) -> Div {
    let (above, below) = measures.margins;
    let letters = (&font(drawing.look.heading), measures.letters);
    let (size, height) = drawing.easel.fitting.fitted(LINES, letters, room);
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
    let told = ReadPart::new("title", LINES.join(" "), PartRole::Heading);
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
