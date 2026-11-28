use std::rc::Rc;

use gpui::{
    App, ElementId, FontWeight, Hsla, InteractiveElement as _, IntoElement, ParentElement as _,
    Pixels, RenderOnce, Rgba, SharedString, StatefulInteractiveElement as _, Styled as _, Window,
    div, px,
};

use crate::display::stage_panel::stage_action_kind::StageActionKind;
use crate::display::stage_panel::stage_action_size::StageActionSize;
use crate::display::stage_panel::stage_spinner::stage_spinner;
use crate::foundation::motion::hover;
use crate::foundation::{Palette, Pose, Surface, Theme};

const HOVER_BRIGHTNESS: f32 = 1.08;

type Press = Rc<dyn Fn(&mut Window, &mut App)>;

/// The pill button of a stage, also used outside a [`StagePanel`](crate::StagePanel).
#[derive(IntoElement)]
pub struct StageAction {
    id: &'static str,
    label: SharedString,
    kind: StageActionKind,
    size: StageActionSize,
    min_width: Pixels,
    blocked: bool,
    loading: bool,
    on_press: Option<Press>,
}

impl StageAction {
    /// The action a stage proposes, filled with the accent.
    pub fn primary(
        id: &'static str,
        label: impl Into<SharedString>,
    ) -> Self {
        Self::of(StageActionKind::Primary, (id, label.into()))
    }

    /// An action beside the proposed one, filled only under the pointer.
    pub fn quiet(
        id: &'static str,
        label: impl Into<SharedString>,
    ) -> Self {
        Self::of(StageActionKind::Quiet, (id, label.into()))
    }

    fn of(
        kind: StageActionKind,
        (id, label): (&'static str, SharedString),
    ) -> Self {
        Self {
            id,
            label,
            kind,
            size: StageActionSize::default(),
            min_width: px(0.0),
            blocked: false,
            loading: false,
            on_press: None,
        }
    }

    /// Greys the action out and ignores its presses.
    #[must_use]
    pub fn blocked(mut self) -> Self {
        self.blocked = true;
        self
    }

    /// Spins in place of the label and ignores presses.
    #[must_use]
    pub fn loading(mut self) -> Self {
        self.loading = true;
        self
    }

    /// Draws the smaller pill.
    #[must_use]
    pub fn compact(mut self) -> Self {
        self.size = StageActionSize::Compact;
        self
    }

    /// Calls `handler` when pressed.
    #[must_use]
    pub fn on_press(
        mut self,
        handler: impl Fn(&mut Window, &mut App) + 'static,
    ) -> Self {
        self.on_press = Some(Rc::new(handler));
        self
    }

    pub(super) fn at_least(
        mut self,
        width: Pixels,
    ) -> Self {
        self.min_width = width;
        self
    }

    fn shades(
        &self,
        palette: &Palette,
    ) -> (Hsla, Hsla, Hsla) {
        if self.blocked {
            let soft = palette.accent();
            return (soft, soft, palette.muted_foreground());
        }
        match self.kind {
            StageActionKind::Primary => {
                let accent = palette.primary();
                (accent, brightened(accent), palette.primary_foreground())
            },
            StageActionKind::Quiet => {
                let soft = palette.accent();
                (soft.opacity(0.0), soft, palette.foreground())
            },
        }
    }
}

impl std::fmt::Debug for StageAction {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("StageAction")
            .field("id", &self.id)
            .finish_non_exhaustive()
    }
}

fn brightened(color: Hsla) -> Hsla {
    let color = Rgba::from(color);
    let up = |channel: f32| (channel * HOVER_BRIGHTNESS).min(1.0);
    Hsla::from(Rgba {
        r: up(color.r),
        g: up(color.g),
        b: up(color.b),
        a: color.a,
    })
}

impl RenderOnce for StageAction {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = Theme::of(cx).palette(Surface::Window);
        let family = Theme::of(cx).ui_family();
        let (rest, over, ink) = self.shades(&palette);
        let id = ElementId::from(self.id);
        let state = hover::track(&id, Pose::Off, window, cx);
        let fill = hover::color(&state, rest..over, window, cx);
        let selector = self.id;
        let turning = self
            .loading
            .then(|| stage_spinner(self.id, (self.size.text(), ink)));
        let label_ink = turning.as_ref().map_or(ink, |_| ink.opacity(0.0));
        let pill = div()
            .id(id)
            .relative()
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .h(self.size.height())
            .min_w(self.min_width)
            .px(self.size.padding(self.kind))
            .rounded_full()
            .bg(fill)
            .text_color(label_ink)
            .text_size(self.size.text())
            .font_family(family)
            .font_weight(FontWeight::MEDIUM)
            .whitespace_nowrap()
            .on_hover(hover::listener(&state))
            .debug_selector(move || selector.into())
            .child(self.label)
            .children(turning);
        let idle = !(self.blocked || self.loading);
        let Some(press) = self.on_press.filter(|_| idle) else {
            return pill;
        };
        pill.cursor_pointer()
            .on_click(move |_, window, cx| press(window, cx))
    }
}

#[cfg(test)]
mod tests {
    use gpui::rgba;

    use super::*;
    use crate::test_support::channels::channel_byte;

    fn bytes(color: Hsla) -> [u8; 4] {
        let color = Rgba::from(color);
        [color.r, color.g, color.b, color.a].map(channel_byte)
    }

    #[test]
    fn hovering_brightens_each_channel_and_clamps() {
        let found = brightened(rgba(0x6419_faff).into());
        assert_eq!(bytes(found), [108, 27, 255, 255]);
    }

    #[test]
    fn a_blocked_action_is_soft_and_has_no_hover() {
        let theme = Theme::default();
        let palette = theme.palette(Surface::Window);
        let blocked = StageAction::primary("go", "Go").blocked();
        let (rest, over, ink) = blocked.shades(&palette);
        assert_eq!((rest, over), (palette.accent(), palette.accent()));
        assert_eq!(ink, palette.muted_foreground());
    }
}
