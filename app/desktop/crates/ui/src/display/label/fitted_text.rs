mod fitted;
mod fitting;
mod pieces;

use std::cell::RefCell;
use std::rc::Rc;

use gpui::{
    App, AvailableSpace, Bounds, Div, Element, ElementId, GlobalElementId, InspectorElementId,
    InteractiveElement as _, LayoutId, ParentElement as _, Pixels, SharedString, Style,
    Styled as _, Window, div, point, px, size,
};

use fitted::Fitted;
use fitting::Fitting;
pub use pieces::pieces;

use crate::foundation::Theme;

#[derive(Debug)]
pub struct FittedText {
    text: SharedString,
    letters: (f32, f32),
    most: (f32, f32),
}

impl FittedText {
    fn new(
        text: impl Into<SharedString>,
        letters: (f32, f32),
        most: (f32, f32),
    ) -> Self {
        Self {
            text: text.into(),
            letters,
            most,
        }
    }

    pub fn line(
        text: impl Into<SharedString>,
        letters: (f32, f32),
        (height, scale): (f32, f32),
    ) -> Div {
        let (size, line) = (letters.0 * scale, letters.1 * scale);
        if scale >= Theme::ACCESSIBILITY_TEXT_SCALE {
            let text = Self::new(text, (size, line), (height, 1.0 / scale));
            let called = text.text.clone();
            let fitted = div().debug_selector(move || format!("fitted {called}"));
            return fitted.min_w_0().child(text);
        }
        let cut = div().min_w_0().truncate().text_size(px(size));
        cut.line_height(px(line)).child(text.into())
    }
}

impl Element for FittedText {
    type RequestLayoutState = Rc<RefCell<Option<Fitted>>>;
    type PrepaintState = ();

    fn id(&self) -> Option<ElementId> {
        None
    }

    fn source_location(&self) -> Option<&'static core::panic::Location<'static>> {
        None
    }

    fn request_layout(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        window: &mut Window,
        _: &mut App,
    ) -> (LayoutId, Self::RequestLayoutState) {
        let fitting = Fitting::new(
            self.text.clone(),
            &window.text_style(),
            [self.letters, self.most],
        );
        let held = Self::RequestLayoutState::default();
        let found = Rc::clone(&held);
        let measure = move |known: gpui::Size<Option<Pixels>>,
                            available: gpui::Size<AvailableSpace>,
                            window: &mut Window,
                            _: &mut App| {
            let room = match available.width {
                AvailableSpace::Definite(room) => room,
                AvailableSpace::MinContent => Pixels::ZERO,
                AvailableSpace::MaxContent => Pixels::MAX,
            };
            let fitted = fitting.within(f32::from(known.width.unwrap_or(room)), window);
            let (width, height) = fitted.size();
            found.replace(Some(fitted));
            size(px(width.ceil()), px(height))
        };
        let layout = window.request_measured_layout(Style::default(), measure);
        (layout, held)
    }

    fn prepaint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        _: Bounds<Pixels>,
        _: &mut Self::RequestLayoutState,
        _: &mut Window,
        _: &mut App,
    ) {
    }

    fn paint(
        &mut self,
        _: Option<&GlobalElementId>,
        _: Option<&InspectorElementId>,
        bounds: Bounds<Pixels>,
        held: &mut Self::RequestLayoutState,
        (): &mut (),
        window: &mut Window,
        cx: &mut App,
    ) {
        let Some(fitted) = held.take() else {
            return;
        };
        let mut top = bounds.top();
        for line in &fitted.lines {
            let at = point(bounds.left(), top);
            let align = window.text_style().text_align;
            let painted = line.paint(at, px(fitted.line), align, Some(bounds), window, cx);
            told_of(painted);
            top += line.size(px(fitted.line)).height;
        }
    }
}

fn told_of(painted: gpui::Result<()>) {
    if let Err(error) = painted {
        tracing::warn!(%error, "a fitted text could not be painted");
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::testing::test_support::probe::measure;

    #[gpui::test]
    fn a_line_goes_on_in_the_next_only_at_an_accessibility_size(cx: &mut TestAppContext) {
        const SHORT: &str = "Round the prices";
        const LETTERS: (f32, f32) = (20.0, 22.0);
        for (scale, is_wrapped) in [(1.0, false), (1.4, false), (1.7, true), (3.1, true)] {
            let line = move || FittedText::line(SHORT, LETTERS, (44.0 * scale, scale));
            let boxed = move || div().w(px(100.0 * scale)).flex().flex_col();
            let bounds = measure(cx, move |_, _| boxed().child(line()));
            let lines = f32::from(bounds.size.height) / scale / LETTERS.1;
            assert_eq!(lines > 1.1, is_wrapped, "{scale}: {lines}");
        }
    }

    #[gpui::test]
    fn it_stays_within_the_box_it_is_given(cx: &mut TestAppContext) {
        const NAME: &str = "Round the prices of the harbour shop to cents";
        for (width, height) in [(400.0, 30.0), (200.0, 60.0), (90.0, 100.0)] {
            let text = move || FittedText::new(NAME, (40.0, 44.0), (height, 0.2));
            let boxed = move || div().w(px(width)).flex().flex_col();
            let bounds = measure(cx, move |_, _| boxed().child(text()));
            assert!(bounds.size.height <= px(height), "{width}: {bounds:?}");
            assert!(bounds.size.height > px(height / 3.0), "{width}: {bounds:?}");
        }
    }
}
