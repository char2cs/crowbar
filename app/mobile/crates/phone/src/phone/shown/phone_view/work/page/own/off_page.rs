use gpui::{
    App, Context, InteractiveElement as _, IntoElement, ParentElement as _, Render, SharedString,
    StatefulInteractiveElement as _, Styled as _, WeakEntity, Window, div, px,
};
use settings::PageId;
use store::extensions::ViewTarget;
use ui::{ClickTarget as _, PartRole, ReadPart, Readable as _, Surface, Theme, touch_wash};

use crate::phone::shown::phone_view::PhoneView;

const OFF: &str = "page-off";
const SETTINGS: (&str, &str) = ("page-off-settings", "Open Settings");
const TEXT: f32 = 17.0;
const REACH: f32 = 44.0;
const EDGE: f32 = 18.0;
const GAP: f32 = 12.0;

#[derive(Debug)]
pub(crate) struct OffPage {
    said: SharedString,
    settings: PageId,
    phone: WeakEntity<PhoneView>,
}

impl OffPage {
    pub(crate) fn new(
        view: &ViewTarget,
        phone: WeakEntity<PhoneView>,
    ) -> Self {
        Self {
            said: format!("{} is off", view.name).into(),
            settings: PageId::of_extension(&view.extension),
            phone,
        }
    }

    fn open_settings(
        &self,
        cx: &mut App,
    ) {
        let page = self.settings.clone();
        let opened = self
            .phone
            .update(cx, |phone, _| phone.open_settings(Some(page)));
        if let Err(error) = opened {
            tracing::debug!(%error, "the phone closes and opens no settings");
        }
    }
}

impl Render for OffPage {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Ground);
        let (id, name) = SETTINGS;
        let line = div()
            .text_color(palette.muted_foreground())
            .child(self.said.clone())
            .readable(ReadPart::new(OFF, self.said.clone(), PartRole::Text));
        let button = div()
            .id(id)
            .debug_selector(move || id.into())
            .relative()
            .flex()
            .items_center()
            .min_h(px(REACH))
            .px(px(EDGE))
            .rounded_full()
            .border_1()
            .border_color(palette.border())
            .text_color(palette.foreground())
            .click_target()
            .child(touch_wash(palette.accent(), px(REACH / 2.0)))
            .child(name)
            .readable(ReadPart::button(id, name))
            .on_click(cx.listener(|this, _, _, cx| this.open_settings(cx)));
        div()
            .size_full()
            .flex()
            .flex_col()
            .items_center()
            .justify_center()
            .gap(px(GAP))
            .px(px(EDGE))
            .font_family(theme.ui_family())
            .text_size(px(TEXT * theme.ui_scale()))
            .text_center()
            .child(line)
            .child(button)
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;
    use ui::Theme;

    use crate::phone::route::Route;
    use crate::phone::shown::phone_view::panels::test_support::pages;
    use crate::phone::shown::phone_view::work::page::own::test_support::{
        ROW, Standing, own_the_page, unopened, with_a_page,
    };
    use crate::phone::shown::test_support::opened::begin;

    #[gpui::test]
    fn an_open_page_says_that_its_extension_is_off_and_comes_back(cx: &mut TestAppContext) {
        let mut opened = unopened(cx);
        with_a_page(&mut opened, Standing::On);
        opened.press_part("row inv demo");
        opened.press_part(ROW);
        let title = opened.part_label("title-thread");
        with_a_page(&mut opened, Standing::Off);
        opened.settle();
        assert_eq!(opened.web.shown(), None);
        let view = opened.ear.view.clone();
        let is_loading = view.read_with(&opened.window, |view, cx| view.work.is_loading(cx));
        assert!(!is_loading, "nothing is awaited");
        assert_eq!(opened.part_label("page-off"), "Flows is off");
        assert_eq!(opened.part_label("title-thread"), title);
        assert!(opened.find_part("open-code-thread").is_none());
        opened.press_part("page-off-settings");
        let page = pages(&opened).pop();
        assert_eq!(page.as_deref(), Some("extension-flows"));
        with_a_page(&mut opened, Standing::On);
        opened.settle();
        assert!(opened.find_part("page-off").is_none());
        assert!(opened.web.address().contains("/panes/ext/flows/"));
    }

    #[gpui::test]
    fn a_thread_opened_before_the_first_rest_says_that_its_extension_is_off(
        cx: &mut TestAppContext
    ) {
        let start = (Route::default(), px(402.0));
        let mut opened = begin(cx, start, DemoShell::rich());
        own_the_page((&mut opened, "chat"), Standing::Off);
        opened.press_part("row inv demo");
        opened.press_part("row inv chat");
        assert_eq!(opened.rested(), 0, "nothing came to rest yet");
        assert_eq!(opened.part_label("page-off"), "Flows is off");
        opened.frame();
        assert_eq!(opened.rested(), 1, "an extension that is off is waited for");
        opened.settle();
        assert_eq!(opened.part_label("page-off"), "Flows is off");
        own_the_page((&mut opened, "chat"), Standing::On);
        opened.settle();
        assert!(opened.find_part("page-off").is_none());
        assert!(opened.web.address().contains("/panes/ext/flows/"));
    }

    #[gpui::test]
    fn the_way_to_the_settings_holds_its_words_in_large_text(cx: &mut TestAppContext) {
        let mut opened = unopened(cx);
        with_a_page(&mut opened, Standing::On);
        opened.press_part("row inv demo");
        opened.press_part(ROW);
        with_a_page(&mut opened, Standing::Off);
        opened
            .window
            .update(|_, cx| Theme::app(cx).with_text_scale(3.0).install(cx));
        opened.settle();
        let button = opened.window.debug_bounds("page-off-settings").expect("it");
        assert!(button.size.height >= px(82.0), "{button:?}");
    }
}
