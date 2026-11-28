use std::time::Instant;

use gpui::{
    AnyElement, App, Context, Div, ElementId, Entity, FontWeight, InteractiveElement, IntoElement,
    ParentElement, SharedString, Stateful, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Command, Host, HostKind, HostTone, Intent};
use ui::{Icon, IconName, IconWeight, Motion, Palette, Pose, Surface, Theme, Tooltip, radius};

use crate::column::space_list::chip_motion::ChipMotion;
use crate::sidebar::{ICON_LARGE, Sidebar, TEXT_SMALL};

const HEIGHT: f32 = 32.0;
const PADDING: f32 = 8.0;
const RADIUS: f32 = 9.0;
const NAME_MAX: f32 = 110.0;
const NAME_GAP: f32 = 7.0;
const OFFLINE: f32 = 0.5;
const DOT: f32 = 6.0;
const DOT_RIGHT: f32 = -2.0;
const DOT_BOTTOM: f32 = -1.0;
const UNSETTLED_ALPHA: f32 = 0.65;

type Clocked = (Instant, Motion);

pub(crate) fn host_icon(
    host: &Host,
    palette: &Palette,
) -> Div {
    let name = match host.kind {
        HostKind::Local => IconName::Desktop,
        HostKind::Remote => IconName::Cloud,
    };
    div()
        .relative()
        .flex_none()
        .size(ICON_LARGE)
        .child(Icon::new(name).weight(IconWeight::Regular).size(ICON_LARGE))
        .child(dot(host, palette))
}

fn dot(
    host: &Host,
    palette: &Palette,
) -> Div {
    let base = div()
        .absolute()
        .right(px(DOT_RIGHT))
        .bottom(px(DOT_BOTTOM))
        .size(px(DOT))
        .rounded(radius::FULL);
    match host.state.tone() {
        HostTone::Online => base.bg(palette.success()),
        HostTone::Offline => base.bg(palette.destructive()),
        HostTone::NeedsAttention => base.bg(palette.warning()),
        HostTone::Unsettled => base
            .border_1()
            .border_color(palette.muted_foreground().opacity(UNSETTLED_ALPHA)),
    }
}

fn shade_of(host: &Host) -> f32 {
    match host.state.tone() {
        HostTone::Offline => OFFLINE,
        HostTone::Online | HostTone::NeedsAttention | HostTone::Unsettled => 1.0,
    }
}

fn name_of(
    host: &Host,
    (open, ink): (f32, f32),
) -> Div {
    let selector = format!("host-name-{}", host.id.as_str());
    div()
        .debug_selector(move || selector)
        .max_w(px(NAME_MAX * open))
        .ml(px(NAME_GAP * open))
        .overflow_hidden()
        .whitespace_nowrap()
        .opacity(ink)
        .child(host.name.clone())
}

fn hovering(state: Entity<ChipMotion>) -> impl Fn(&bool, &mut Window, &mut App) + 'static {
    move |hovered, _, cx| {
        let pointed = Pose::from(*hovered);
        state.update(cx, |motion, _| motion.hovered = pointed);
        cx.notify(state.entity_id());
    }
}

fn shell(
    id: ElementId,
    (motion, clock): (ChipMotion, Clocked),
    palette: &Palette,
) -> Stateful<Div> {
    let selector = id.to_string();
    div()
        .id(id)
        .debug_selector(move || selector)
        .flex()
        .flex_none()
        .items_center()
        .h(px(HEIGHT))
        .px(px(PADDING))
        .rounded(px(RADIUS))
        .text_size(TEXT_SMALL)
        .font_weight(FontWeight::MEDIUM)
        .cursor_pointer()
        .bg(palette.sidebar_element_hover().opacity(motion.fill(clock)))
        .opacity(motion.shade(clock))
}

impl Sidebar {
    pub(super) fn host_chip(
        &self,
        (host, chosen): (&Host, Pose),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let id = ElementId::from(SharedString::from(format!(
            "host-chip-{}",
            host.id.as_str()
        )));
        let clock = (self.clock.now(), Motion::of(cx));
        let look = (chosen, shade_of(host));
        let state = window.use_keyed_state((id.clone(), "motion"), cx, move |_, _| {
            ChipMotion::resting(look)
        });
        let motion = state.update(cx, |motion, _| {
            motion.aim(look, clock);
            *motion
        });
        if motion.is_running(clock) {
            window.request_animation_frame();
        }
        let palette = &Theme::of(cx).palette(Surface::Chrome);
        let command = Command::SelectHost(host.id.clone());
        let chip = shell(id.clone(), (motion, clock), palette)
            .on_hover(hovering(state))
            .on_click(cx.listener(move |this, _, window, cx| {
                this.apply(Intent::Send(command.clone()), window, cx);
            }))
            .child(host_icon(host, palette))
            .child(name_of(host, (motion.name(clock), motion.ink(clock))));
        Tooltip::new((id, "tip"), host.name.clone(), chip).into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{HostId, HostState};

    use super::*;
    use crate::test_support::measure;
    use crate::test_support::prelude::*;

    fn host(kind: HostKind) -> Host {
        Host {
            id: HostId::from("h"),
            name: "h".into(),
            kind,
            state: HostState::Up,
            endpoint: None,
        }
    }

    #[gpui::test]
    fn the_host_icon_is_sixteen_pixels_tall(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, cx| {
            let palette = &Theme::of(cx).palette(Surface::Chrome);
            host_icon(&host(HostKind::Remote), palette)
        });
        assert_eq!(f32::from(bounds.size.height), 16.0);
    }
}
