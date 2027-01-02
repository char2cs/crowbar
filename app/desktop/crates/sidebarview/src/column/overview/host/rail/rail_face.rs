use gpui::prelude::FluentBuilder as _;
use gpui::{
    Div, ElementId, FontWeight, InteractiveElement, ParentElement, SharedString, Stateful, Styled,
    div, px,
};
use sidebar::{Host, HostTone};
use ui::{ClickTarget as _, Icon, IconName, Palette, Pose, radius};

use crate::column::overview::host::rail::host_icon::host_icon;
use crate::panels::washed_on_hover;
use crate::sidebar::SCALED_SMALL;

const GAP: f32 = 4.0;
const MARGIN_X: f32 = 8.0;
const MARGIN_Y: f32 = 3.0;
const PADDING_Y: f32 = 11.0;
const NAME_PADDING: f32 = 4.0;
const CHOSEN_INK: f32 = 0.1;
const OFFLINE: f32 = 0.55;
const GLYPH: (f32, f32) = (23.0, 7.0);

#[derive(Debug, Clone, Copy)]
pub struct RailFace<'a> {
    palette: &'a Palette,
    dress: fn(Div) -> Div,
}

impl<'a> RailFace<'a> {
    pub fn new(palette: &'a Palette) -> Self {
        let dress = Div::truncate;
        Self { palette, dress }
    }

    #[must_use]
    pub fn with_whole_names(self) -> Self {
        let dress = Div::text_center;
        Self { dress, ..self }
    }

    fn name(
        self,
        name: impl Into<SharedString>,
    ) -> Div {
        let shell = div().max_w_full().px(px(NAME_PADDING));
        (self.dress)(shell).child(name.into())
    }

    pub fn host(
        self,
        host: &Host,
        chosen: Pose,
    ) -> Stateful<Div> {
        let id = format!("rail-host-{}", host.id.as_str());
        let glyph = (px(GLYPH.0), px(GLYPH.1));
        let away = host.state.tone() == HostTone::Offline;
        tab_shell(id.into(), chosen, self.palette)
            .when(away, |tab| tab.opacity(OFFLINE))
            .child(host_icon(host, glyph, self.palette))
            .child(self.name(host.name.clone()))
    }

    pub fn button(
        self,
        id: &'static str,
        (icon, name): (IconName, &'static str),
    ) -> Stateful<Div> {
        tab_shell(id.into(), Pose::Off, self.palette)
            .child(Icon::new(icon).size(px(GLYPH.0)))
            .child(self.name(name))
    }
}

fn tab_shell(
    id: SharedString,
    chosen: Pose,
    palette: &Palette,
) -> Stateful<Div> {
    let ink = palette.foreground();
    let selector = id.clone();
    let tab = div()
        .id(ElementId::from(id))
        .debug_selector(move || selector.to_string())
        .flex()
        .flex_col()
        .flex_none()
        .items_center()
        .gap(px(GAP))
        .mx(px(MARGIN_X))
        .my(px(MARGIN_Y))
        .py(px(PADDING_Y))
        .rounded(radius::LG)
        .text_size(SCALED_SMALL)
        .font_weight(FontWeight::SEMIBOLD)
        .cursor_pointer();
    let tab = tab.click_target();
    match chosen {
        Pose::On => tab.bg(ink.opacity(CHOSEN_INK)),
        Pose::Off => washed_on_hover(tab, palette),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{App, Pixels, TestAppContext, Window};
    use sidebar::{HostId, HostKind, HostState};
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::measure;

    type Face = for<'a> fn(RailFace<'a>) -> RailFace<'a>;

    const STRIP: f32 = 88.0;
    const CUT: Face = |face| face;
    const WHOLE: Face = |face| face.with_whole_names();

    fn high(
        cx: &mut TestAppContext,
        name: &'static str,
        face: Face,
    ) -> Pixels {
        let drawn = move |window: &mut Window, cx: &mut App| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            let tab = face(RailFace::new(palette)).host(&host(name), Pose::Off);
            div().w(px(STRIP)).flex().flex_col().child(tab)
        };
        measure(cx, drawn).size.height
    }

    fn host(name: &str) -> Host {
        Host {
            id: HostId::from("h"),
            name: name.into(),
            kind: HostKind::Remote,
            state: HostState::Up,
            endpoint: None,
        }
    }

    #[gpui::test]
    fn a_host_and_a_button_are_as_high_as_each_other(cx: &mut TestAppContext) {
        let host = measure(cx, |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            RailFace::new(palette).host(&host("Studio"), Pose::Off)
        });
        let button = measure(cx, |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            RailFace::new(palette).button("add", (IconName::Plus, "Add host"))
        });
        assert_eq!(host.size.height, button.size.height);
        assert!(host.size.height >= px(44.0), "a finger's room");
    }

    #[gpui::test]
    fn a_whole_name_goes_on_below_itself_also_in_the_middle_of_a_word(cx: &mut TestAppContext) {
        let one = high(cx, "Studio", CUT);
        for name in ["Mateo’s own studio", "Buildcomputerinthecloud"] {
            assert_eq!(high(cx, name, CUT), one, "{name}");
            assert!(high(cx, name, WHOLE) > one, "{name}");
        }
    }
}
