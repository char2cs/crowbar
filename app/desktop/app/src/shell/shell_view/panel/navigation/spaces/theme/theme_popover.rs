mod editor_hosting;
mod hosting;
#[cfg(test)]
mod test_support;

use std::rc::Rc;
use std::time::Duration;

use gpui::{
    Animation, AnimationExt as _, AnyElement, App, BoxShadow, Div, Entity, FocusHandle,
    InteractiveElement as _, ParentElement as _, Pixels, StatefulInteractiveElement as _,
    Styled as _, Subscription, Window, deferred, div, point, px, rgba,
};
use sidebar::DockSide;
use themepicker::ThemePicker;
use ui::{Float, Motion, Portal, SPRING, Shaped, layer, radius};

use crate::shell::shell_view::panel::navigation::spaces::theme::theme_editor::ThemeEditor;

const FADE: Duration = Duration::from_millis(250);
const BOTTOM: Pixels = px(52.0);
const SIDE: Pixels = px(10.0);
const SHADOW_INK: u32 = 0x0000_009e;
const SHADOW_DROP: Pixels = px(30.0);
const SHADOW_BLUR: Pixels = px(80.0);
const SHADOW_SPREAD: Pixels = px(-20.0);

type Close = Rc<dyn Fn(&mut Window, &mut App)>;

pub(crate) struct ThemePopover {
    space: String,
    editor: ThemeEditor,
    back: Option<FocusHandle>,
    _changed: Subscription,
    _space: Subscription,
}

impl ThemePopover {
    fn layer(
        &self,
        side: DockSide,
        close: Close,
    ) -> Portal {
        let picker = self.editor.picker.clone();
        Portal::cover("theme-popover", move |_, cx| {
            let shown = placed(side, card(&picker, cx));
            div()
                .relative()
                .size_full()
                .child(away(Rc::clone(&close)))
                .child(deferred(shown).with_priority(layer::MENU))
        })
        .float(Float::Popover)
    }
}

fn away(close: Close) -> AnyElement {
    ui::click_away("theme-popover-away", move |window, cx| close(window, cx))
}

fn drop_shadow() -> BoxShadow {
    BoxShadow {
        color: rgba(SHADOW_INK).into(),
        offset: point(px(0.0), SHADOW_DROP),
        blur_radius: SHADOW_BLUR,
        spread_radius: SHADOW_SPREAD,
        inset: false,
    }
}

fn eased(at: f32) -> f32 {
    SPRING.ease(at).min(1.0)
}

fn entrance(cx: &App) -> Animation {
    Animation::new(Motion::of(cx).duration(FADE)).with_easing(eased)
}

fn card(
    picker: &Entity<ThemePicker>,
    cx: &App,
) -> Div {
    let card = div()
        .id("theme-popover-card")
        .flex()
        .flex_col()
        .min_h_0()
        .overflow_y_scroll()
        .occlude()
        .rounded(radius::XXL)
        .shadow(vec![drop_shadow()])
        .child(div().flex_none().child(picker.clone()))
        .with_animation("theme-popover-enter", entrance(cx), |card, shown| {
            card.opacity(shown)
        });
    div()
        .flex()
        .flex_col()
        .min_h_0()
        .child(Shaped::solid(card, radius::XXL))
}

fn placed(
    side: DockSide,
    card: Div,
) -> Div {
    let held = div()
        .absolute()
        .top(SIDE)
        .bottom(BOTTOM)
        .flex()
        .flex_col()
        .justify_end();
    let held = match side {
        DockSide::Left => held.left(SIDE),
        DockSide::Right => held.right(SIDE),
    };
    held.child(card)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_fade_never_overshoots_full_opacity() {
        const CASES: &[(f32, f32)] = &[(0.0, 0.0), (0.73, 1.0), (1.0, 1.0)];
        for &(at, shown) in CASES {
            assert!((eased(at) - shown).abs() < 1e-5, "{at}");
        }
    }
}
