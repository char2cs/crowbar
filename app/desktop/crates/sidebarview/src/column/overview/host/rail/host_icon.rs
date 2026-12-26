use gpui::{Div, ParentElement, Pixels, Styled, div, px};
use sidebar::{Host, HostKind, HostTone};
use ui::{Icon, IconName, Palette, radius};

use crate::sidebar::ICON_LARGE;

const DOT_RIGHT: f32 = -2.0;
const DOT_BOTTOM: f32 = -1.0;

pub(crate) const BUTTON_GLYPH: (Pixels, Pixels) = (ICON_LARGE, px(6.0));

pub(crate) fn host_icon(
    host: &Host,
    (icon, dot): (Pixels, Pixels),
    palette: &Palette,
) -> Div {
    let name = match host.kind {
        HostKind::Local => IconName::Desktop,
        HostKind::Remote => IconName::Cloud,
    };
    div()
        .relative()
        .flex_none()
        .size(icon)
        .child(Icon::new(name).size(icon))
        .child(status_dot(host, dot, palette))
}

fn status_dot(
    host: &Host,
    size: Pixels,
    palette: &Palette,
) -> Div {
    let fill = match host.state.tone() {
        HostTone::Online => palette.success(),
        HostTone::Offline => palette.destructive(),
        HostTone::NeedsAttention | HostTone::Unsettled => palette.warning(),
    };
    div()
        .absolute()
        .right(px(DOT_RIGHT))
        .bottom(px(DOT_BOTTOM))
        .size(size)
        .rounded(radius::FULL)
        .bg(fill)
}

#[cfg(test)]
mod tests {
    use sidebar::{HostId, HostState};
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::prelude::*;
    use crate::test_support::{measure, mount};

    fn host(state: HostState) -> Host {
        Host {
            id: HostId::from("h"),
            name: "h".into(),
            kind: HostKind::Remote,
            state,
            endpoint: None,
        }
    }

    #[gpui::test]
    fn the_host_icon_is_as_large_as_asked(cx: &mut TestAppContext) {
        let bounds = measure(cx, |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            host_icon(&host(HostState::Up), BUTTON_GLYPH, palette)
        });
        assert_eq!(f32::from(bounds.size.height), 16.0);
    }

    #[gpui::test]
    fn connecting_is_orange(cx: &mut TestAppContext) {
        let cx = mount(cx, |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            host_icon(&host(HostState::Probing), BUTTON_GLYPH, palette)
        });
        let orange = cx.update(|window, cx| {
            let wanted = Theme::of(window, cx).palette(Surface::Chrome).warning();
            let quads = window.painted_quads();
            let mut fills = quads.iter().filter_map(|quad| quad.background.as_solid());
            fills.any(|fill| fill == wanted)
        });
        assert!(orange);
    }
}
