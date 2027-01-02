use gpui::{WrappedLine, px};

#[derive(Debug)]
pub struct Fitted {
    pub(super) lines: Vec<WrappedLine>,
    pub(super) line: f32,
}

impl Fitted {
    pub(super) fn size(&self) -> (f32, f32) {
        let sizes = self.lines.iter().map(|line| line.size(px(self.line)));
        sizes.fold((0.0, 0.0), |(width, height), line| {
            let (wide, high) = (f32::from(line.width), f32::from(line.height));
            (f32::max(width, wide), height + high)
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, TextStyle};

    use super::*;

    #[gpui::test]
    fn it_is_as_wide_as_its_longest_line_and_as_high_as_all(cx: &mut TestAppContext) {
        let window = cx.add_empty_window();
        let fitted = window.update(|window, _| {
            let run = TextStyle::default().to_run(6);
            let system = window.text_system();
            let lines = system.shape_text("a\nbbbb".into(), px(20.0), &[run], None, None);
            let lines = lines.expect("the lines").into_iter().collect();
            Fitted { lines, line: 22.0 }
        });
        let widths = fitted.lines.iter().map(|line| f32::from(line.width()));
        let widest = widths.fold(0.0, f32::max);
        assert_eq!(fitted.size(), (widest, 44.0));
    }
}
