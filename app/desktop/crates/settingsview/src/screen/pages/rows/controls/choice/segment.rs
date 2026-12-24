use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, ClickEvent, ElementId, InteractiveElement as _, IntoElement, MouseButton,
    ParentElement as _, Pixels, RenderOnce, SharedString, StatefulInteractiveElement as _,
    Styled as _, Window, div, px,
};
use ui::{ClickTarget as _, Modality, Pose, Surface, Theme, focus_ring, shadow};

const HEIGHT: Pixels = px(24.0);
const PADDING: Pixels = px(12.0);
const CORNER: Pixels = px(7.0);
const TEXT: Pixels = px(12.5);
const LIFT_ALPHA: f32 = 31.0 / 255.0;

type Choose = Box<dyn Fn(&ClickEvent, &mut Window, &mut App)>;

#[derive(IntoElement)]
pub(super) struct Segment {
    name: SharedString,
    label: SharedString,
    pose: Pose,
    choose: Choose,
}

impl Segment {
    pub(super) fn new(
        name: String,
        label: &str,
        choose: impl Fn(&ClickEvent, &mut Window, &mut App) + 'static,
    ) -> Self {
        Self {
            name: name.into(),
            label: label.to_owned().into(),
            pose: Pose::Off,
            choose: Box::new(choose),
        }
    }

    pub(super) fn posed(
        mut self,
        pose: Pose,
    ) -> Self {
        self.pose = pose;
        self
    }
}

impl RenderOnce for Segment {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let id = ElementId::from(self.name.clone());
        let kept = window.use_keyed_state((id.clone(), "focus"), cx, |_, cx| {
            cx.focus_handle().tab_stop(true)
        });
        let focus = kept.read(cx).clone();
        let rung = Modality::rings(&focus, window, cx);
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let name = self.name;
        div()
            .id(id)
            .debug_selector(move || name.to_string())
            .flex()
            .items_center()
            .h(HEIGHT)
            .px(PADDING)
            .rounded(CORNER)
            .text_size(TEXT)
            .cursor_pointer()
            .track_focus(&focus)
            .when(self.pose == Pose::On, |segment| {
                segment.bg(palette.card()).shadow(shadow::xs(LIFT_ALPHA))
            })
            .when(rung, |segment| segment.shadow(focus_ring(&palette)))
            .on_mouse_down(MouseButton::Left, |_, window, _| window.prevent_default())
            .on_click(self.choose)
            .child(self.label)
            .click_target()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn a_segment_is_24_high_and_pads_its_label_by_12(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| Segment::new("s".to_owned(), "", |_, _, _| {}));
        let size = (f32::from(bounds.size.width), f32::from(bounds.size.height));
        assert_eq!(size, (24.0, 24.0));
    }
}
