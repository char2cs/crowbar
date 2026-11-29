mod stage_action;
mod stage_action_kind;
mod stage_action_size;
mod stage_header;
mod stage_pose;
mod stage_shadow;
mod stage_spinner;

use std::rc::Rc;

use gpui::{
    AnyElement, App, Div, InteractiveElement as _, IntoElement, ParentElement as _, Pixels,
    RenderOnce, ScrollHandle, SharedString, Styled as _, Window, div, px,
};

pub use stage_action::StageAction;
pub use stage_pose::StagePose;

use crate::display::scroll_area::ScrollArea;
use crate::display::stage_panel::stage_header::StageHeader;
use crate::display::stage_panel::stage_shadow::panel_shadow;
use crate::foundation::{Surface, Theme};

const WIDTH: Pixels = px(640.0);
const MAX_HEIGHT: Pixels = px(776.0);
const CORNER: Pixels = px(20.0);
const FILL_ALPHA: f32 = 0.95;
const BODY_SIDE: Pixels = px(40.0);
const BODY_ENDS: Pixels = px(20.0);
const ACTION_GAP: Pixels = px(8.0);
const ACTION_SIDE: Pixels = px(40.0);
const ACTION_BOTTOM: Pixels = px(28.0);
const ACTION_MIN_WIDTH: Pixels = px(220.0);

/// The panel of a first-run or startup stage: a title, a scrolling body and its actions.
#[derive(IntoElement)]
pub struct StagePanel {
    header: StageHeader,
    body: Option<AnyElement>,
    body_alpha: f32,
    actions: Vec<StageAction>,
}

impl StagePanel {
    /// A panel headed `title`.
    pub fn new(title: impl Into<SharedString>) -> Self {
        Self {
            header: StageHeader::new(title.into()),
            body: None,
            body_alpha: 1.0,
            actions: Vec::new(),
        }
    }

    /// Adds a paragraph under the title.
    #[must_use]
    pub fn paragraph(
        mut self,
        text: impl Into<SharedString>,
    ) -> Self {
        self.header.paragraphs.push(text.into());
        self
    }

    /// Shows a Back button that calls `on_back`.
    #[must_use]
    pub fn back(
        mut self,
        on_back: impl Fn(&mut Window, &mut App) + 'static,
    ) -> Self {
        self.header.back = Some(Rc::new(on_back));
        self
    }

    /// Fills the middle of the panel.
    #[must_use]
    pub fn body(
        mut self,
        body: impl IntoElement,
    ) -> Self {
        self.body = Some(body.into_any_element());
        self
    }

    /// Draws the title (child 0) and each paragraph after it where `pose` puts it.
    #[must_use]
    pub fn header_poses(
        mut self,
        pose: impl Fn(usize) -> StagePose + 'static,
    ) -> Self {
        self.header.poses = Some(Rc::new(pose));
        self
    }

    /// Fades the middle of the panel to `alpha`.
    #[must_use]
    pub fn body_alpha(
        mut self,
        alpha: f32,
    ) -> Self {
        self.body_alpha = alpha;
        self
    }

    /// Adds an action to the foot of the panel, to the right of those already there.
    #[must_use]
    pub fn action(
        mut self,
        action: StageAction,
    ) -> Self {
        self.actions.push(action);
        self
    }
}

impl std::fmt::Debug for StagePanel {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("StagePanel")
            .field("title", &self.header.title)
            .finish_non_exhaustive()
    }
}

fn scrolled(
    body: Option<AnyElement>,
    (window, cx): (&mut Window, &mut App),
) -> Div {
    let handle = window.use_keyed_state("stage-scroll", cx, |_, _| ScrollHandle::new());
    let centred = div()
        .flex()
        .flex_col()
        .items_center()
        .justify_center()
        .min_h_full()
        .px(BODY_SIDE)
        .py(BODY_ENDS)
        .children(body);
    div()
        .flex_1()
        .min_h_0()
        .child(ScrollArea::new("stage-body", handle.read(cx), centred).marking_overflow())
}

fn footer(actions: Vec<StageAction>) -> Option<Div> {
    let shown = !actions.is_empty();
    let actions = actions
        .into_iter()
        .map(|action| action.at_least(ACTION_MIN_WIDTH));
    shown.then(|| {
        div()
            .flex()
            .flex_none()
            .justify_center()
            .gap(ACTION_GAP)
            .px(ACTION_SIDE)
            .pb(ACTION_BOTTOM)
            .children(actions)
    })
}

impl RenderOnce for StagePanel {
    fn render(
        mut self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let theme = Theme::of(cx);
        let (palette, family) = (theme.palette(Surface::Window), theme.ui_family());
        let height = window.viewport_size().height.min(MAX_HEIGHT);
        div()
            .flex()
            .flex_col()
            .flex_none()
            .w(WIDTH)
            .h(height)
            .overflow_hidden()
            .rounded(CORNER)
            .bg(palette.background().opacity(FILL_ALPHA))
            .text_color(palette.foreground())
            .font_family(family)
            .shadow(panel_shadow(&palette))
            .debug_selector(|| "stage-panel".into())
            .child(self.header)
            .child(scrolled(self.body.take(), (window, cx)).opacity(self.body_alpha))
            .children(footer(self.actions))
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext, VisualTestContext, div, point, px, size};

    use super::*;
    use crate::test_support::probe::open;

    type Fit = (f32, (f32, f32));
    type Hold = fn(StageAction) -> StageAction;

    fn resized(
        cx: &mut VisualTestContext,
        height: f32,
    ) {
        cx.simulate_resize(size(px(900.0), px(height)));
        cx.run_until_parked();
    }

    fn extent(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> (f32, f32) {
        let bounds = cx.debug_bounds(selector).expect(selector);
        (f32::from(bounds.size.width), f32::from(bounds.size.height))
    }

    fn press(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) {
        let bounds = cx.debug_bounds(selector).expect(selector);
        cx.simulate_click(bounds.center(), Modifiers::none());
    }

    #[gpui::test]
    fn the_panel_is_640_wide_and_at_most_776_tall(cx: &mut TestAppContext) {
        const CASES: &[Fit] = &[(1000.0, (640.0, 776.0)), (500.0, (640.0, 500.0))];
        let cx = open(cx, |_, _| {
            StagePanel::new("Title").paragraph("One").paragraph("Two")
        });
        for &(window, panel) in CASES {
            resized(cx, window);
            assert_eq!(extent(cx, "stage-panel"), panel, "in {window}");
            assert_eq!(cx.debug_bounds("stage-back"), None, "not asked for");
        }
    }

    #[gpui::test]
    fn the_body_is_centred_and_scrolls_when_the_window_is_short(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| {
            let body = div()
                .w(px(100.0))
                .h(px(300.0))
                .debug_selector(|| "body".into());
            StagePanel::new("Title").body(body)
        });
        resized(cx, 1000.0);
        let (panel, body) = (cx.debug_bounds("stage-panel"), cx.debug_bounds("body"));
        let (panel, body) = (panel.expect("panel"), body.expect("body"));
        assert_eq!(body.center().x, panel.center().x, "across");
        assert!(body.top() - panel.top() > px(250.0), "down: {body:?}");
        resized(cx, 200.0);
        assert_eq!(extent(cx, "body"), (100.0, 300.0), "kept its height");
    }

    fn thumb_shown(cx: &mut VisualTestContext) -> bool {
        let widths: Vec<f32> = cx.update(|window, _| {
            let scale = window.scale_factor();
            let quads = window.painted_quads().into_iter();
            let filled = quads.filter(|quad| !quad.background.is_transparent());
            filled
                .map(|quad| quad.bounds.size.width.0 / scale)
                .collect()
        });
        widths.iter().any(|width| (width - 6.0).abs() < 0.5)
    }

    #[gpui::test]
    fn a_body_with_more_below_shows_its_scrollbar_unasked(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| {
            let body = div().w(px(100.0)).h(px(300.0));
            StagePanel::new("Title").body(body)
        });
        resized(cx, 1000.0);
        assert!(!thumb_shown(cx), "everything fits");
        resized(cx, 200.0);
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        assert!(thumb_shown(cx), "more below");
    }

    #[gpui::test]
    fn a_blocked_action_does_nothing_when_pressed(cx: &mut TestAppContext) {
        let presses = Rc::new(Cell::new(0));
        let hold: Rc<Cell<Hold>> = Rc::new(Cell::new(StageAction::blocked));
        let (heard, held) = (Rc::clone(&presses), Rc::clone(&hold));
        let cx = open(cx, move |_, _| {
            let heard = Rc::clone(&heard);
            let action = StageAction::primary("go", "Continue")
                .on_press(move |_, _| heard.set(heard.get() + 1));
            StagePanel::new("Title").action(held.get()(action))
        });
        press(cx, "go");
        assert_eq!(presses.get(), 0, "blocked");
        hold.set(std::convert::identity);
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        press(cx, "go");
        assert_eq!(presses.get(), 1, "unblocked");
    }

    #[gpui::test]
    fn a_loading_action_keeps_its_width_and_ignores_presses(cx: &mut TestAppContext) {
        let presses = Rc::new(Cell::new(0));
        let hold: Rc<Cell<Hold>> = Rc::new(Cell::new(std::convert::identity));
        let (heard, held) = (Rc::clone(&presses), Rc::clone(&hold));
        let cx = open(cx, move |_, _| {
            let heard = Rc::clone(&heard);
            let action = StageAction::primary("go", "Restart")
                .on_press(move |_, _| heard.set(heard.get() + 1));
            StagePanel::new("Title").action(held.get()(action))
        });
        let resting = extent(cx, "go");
        hold.set(StageAction::loading);
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        press(cx, "go");
        assert_eq!(presses.get(), 0, "ignored");
        assert_eq!(extent(cx, "go"), resting, "same size");
        assert!(cx.debug_bounds("stage-action-spinner").is_some(), "spins");
    }

    #[gpui::test]
    fn actions_sit_left_to_right_and_are_at_least_220_wide(cx: &mut TestAppContext) {
        let cx = open(cx, |_, _| {
            StagePanel::new("Title")
                .action(StageAction::quiet("later", "Later").compact())
                .action(StageAction::primary("go", "Go"))
        });
        let later = cx.debug_bounds("later").expect("the first action");
        let go = cx.debug_bounds("go").expect("the second action");
        assert!(later.right() + px(8.0) == go.left(), "{later:?} {go:?}");
        assert_eq!(extent(cx, "later"), (220.0, 34.0), "compact");
        assert_eq!(extent(cx, "go"), (220.0, 40.0), "large");
    }

    #[gpui::test]
    fn back_sits_top_left_and_reports_its_press(cx: &mut TestAppContext) {
        let backs = Rc::new(Cell::new(0));
        let heard = Rc::clone(&backs);
        let cx = open(cx, move |_, _| {
            let heard = Rc::clone(&heard);
            StagePanel::new("Title").back(move |_, _| heard.set(heard.get() + 1))
        });
        press(cx, "stage-back");
        assert_eq!(backs.get(), 1, "pressed");
        let panel = cx.debug_bounds("stage-panel").expect("panel");
        let back = cx.debug_bounds("stage-back").expect("back");
        assert_eq!(back.origin - panel.origin, point(px(22.0), px(18.0)));
    }
}
