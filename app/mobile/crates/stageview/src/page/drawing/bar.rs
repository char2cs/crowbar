use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Context, Div, InteractiveElement as _, IntoElement as _, ParentElement as _,
    SharedString, Stateful, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{ClickTarget as _, IconName, PartRole, Readable as _, Surface, Theme, touch_wash};

use crate::page::drawing::icon_button::icon_button;
use crate::page::header::Header;
use crate::page::header_button::HeaderButton;
use crate::page::spot::Spot;
use crate::page::title::Title;
use crate::stage_view::StageView;
use crate::stage_view::stage_event::StageEvent;

const HEIGHT: f32 = 56.0;
const EDGE: f32 = 12.0;
const EDGE_WITHOUT_BUTTON: f32 = 20.0;
const GAP: f32 = 10.0;
const NAME: (f32, f32) = (22.0, 25.0);
const PLACE: (f32, f32) = (11.5, 14.0);
const TITLE_CORNERS: f32 = 10.0;

type Words = (SharedString, Option<SharedString>);

impl StageView {
    pub(crate) fn bar(
        &self,
        (spot, header): (Spot, Option<&Header>),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Div> {
        let leading = self.leading(spot, window, cx);
        if leading.is_none() && header.is_none() {
            return None;
        }
        let edge = leading.as_ref().map_or(EDGE_WITHOUT_BUTTON, |_| EDGE);
        let title = header.map(|header| title((spot, &header.title), window, cx));
        let buttons = header.into_iter().flat_map(|header| &header.buttons);
        let buttons: Vec<_> = buttons
            .map(|button| trailing((spot, button), window, cx))
            .collect();
        let bar = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .h(px(HEIGHT * Theme::of(window, cx).ui_scale().max(1.0)))
            .pl(px(edge))
            .pr(px(EDGE))
            .children(leading)
            .child(div().flex_1().min_w_0().children(title))
            .children(buttons);
        Some(bar)
    }

    fn leading(
        &self,
        spot: Spot,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        if spot == Spot::Level(0) {
            let hosts = button("hosts", IconName::HardDrives, "Hosts");
            let open = cx.listener(|this, _, window, cx| this.open_strip(window, cx));
            let hosts = icon_button(spot, &hosts, window, cx);
            return Some(hosts.on_click(open).into_any_element());
        }
        let is_deeper = matches!(spot, Spot::Level(_));
        if !is_deeper && !self.stage().shows_back(spot.page()) {
            return None;
        }
        let button = button("back", IconName::CaretLeft, "Back");
        let back = cx.listener(move |this, _, window, cx| this.go_back(spot, window, cx));
        let button = icon_button(spot, &button, window, cx);
        Some(button.on_click(back).into_any_element())
    }
}

fn button(
    id: &'static str,
    icon: IconName,
    label: &'static str,
) -> HeaderButton {
    HeaderButton {
        id,
        icon,
        label: label.into(),
    }
}

fn trailing(
    (spot, button): (Spot, &HeaderButton),
    window: &Window,
    cx: &Context<'_, StageView>,
) -> Stateful<Div> {
    let id = button.id;
    let press = cx.listener(move |_, _, _, cx| cx.emit(StageEvent::Button(spot, id)));
    icon_button(spot, button, window, cx).on_click(press)
}

fn title(
    (spot, title): (Spot, &Title),
    window: &Window,
    cx: &Context<'_, StageView>,
) -> AnyElement {
    match title {
        Title::View(view) => view.clone().into_any_element(),
        Title::Words { name, place } => {
            words(spot, (name.clone(), place.clone()), window, cx).into_any_element()
        },
    }
}

fn words(
    spot: Spot,
    words: Words,
    window: &Window,
    cx: &Context<'_, StageView>,
) -> Stateful<Div> {
    let (name, place) = words;
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let scaled = |size: f32| px(size * theme.ui_scale());
    let line = |(size, height): (f32, f32), text: SharedString| {
        let line = div().truncate().text_size(scaled(size));
        line.line_height(scaled(height)).child(text)
    };
    let id = spot.id("title");
    let selector = id.clone();
    let press = cx.listener(move |_, _, _, cx| cx.emit(StageEvent::Title(spot)));
    div()
        .id(id.clone())
        .debug_selector(move || selector.to_string())
        .relative()
        .flex()
        .flex_col()
        .justify_center()
        .h(px(HEIGHT * theme.ui_scale().max(1.0)))
        .click_target()
        .child(touch_wash(palette.accent(), px(TITLE_CORNERS)))
        .child(line(NAME, name.clone()).font_family(theme.heading_family()))
        .when_some(place, |title, place| {
            let place = line(PLACE, place).font_family(theme.mono_family());
            title.child(place.text_color(palette.muted_foreground()))
        })
        .readable((id, name, PartRole::Heading), cx)
        .on_click(press)
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;

    use super::*;
    use crate::page::body::Body;
    use crate::page::filling::Filling;
    use crate::test_support::opened::open;

    fn with_a_button() -> Filling {
        let title = Title::Words {
            name: "main".into(),
            place: Some("crowbar".into()),
        };
        let header = Header {
            title,
            buttons: vec![button("files", IconName::Folder, "Files")],
        };
        Filling {
            header: Some(header),
            body: Body::Empty,
        }
    }

    #[gpui::test]
    fn the_title_and_the_buttons_tell_the_owner_of_the_page(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(402.0)));
        opened.change(|view, _, cx| view.fill(Spot::Code, with_a_button(), cx));
        opened.press("title-code");
        opened.press("files-code");
        let want = [
            StageEvent::Title(Spot::Code),
            StageEvent::Button(Spot::Code, "files"),
        ];
        assert_eq!(opened.heard(), want);
        let bounds = ["back-code", "title-code", "files-code"].map(|part| opened.bounds(part));
        let is_apart = bounds.windows(2).all(|two| two[0].right() <= two[1].left());
        assert!(is_apart, "{bounds:?}");
        assert_eq!(bounds[2].right(), px(402.0 - EDGE));
    }

    #[gpui::test]
    fn an_empty_page_has_its_way_back_and_nothing_else(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Code, px(402.0)));
        opened.change(|view, _, cx| view.fill(Spot::Code, Filling::default(), cx));
        assert!(opened.window.debug_bounds("title-code").is_none());
        opened.press("back-code");
        assert_eq!(opened.stage().opened(), Page::Thread);
    }

    #[gpui::test]
    fn beside_the_list_a_page_needs_no_way_back(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Page::Thread, px(834.0)));
        assert!(opened.window.debug_bounds("back-thread").is_none());
        let title = opened.bounds("title-thread").left();
        let page = opened.bounds("page-thread").left();
        assert_eq!(title - page, px(EDGE_WITHOUT_BUTTON));
    }
}
