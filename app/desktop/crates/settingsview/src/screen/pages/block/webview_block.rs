use gpui::{
    AnyElement, App, FontWeight, InteractiveElement as _, IntoElement, ParentElement as _,
    Styled as _, Window, canvas, div, px,
};
use settings::WebviewSection;
use ui::{ScaledText, Surface, Theme};

use crate::frame::Frame;
use crate::frame::spacing;
use crate::screen::pages::records::extension_state::is_on;
use crate::screen::pages::records::note_text;

const SLOT_HEIGHT: f32 = 240.0;

pub(crate) fn webview_block(
    frame: &Frame<'_>,
    section: &WebviewSection,
    window: &Window,
    cx: &App,
) -> impl IntoElement + use<> {
    let theme = Theme::of(window, cx);
    let name = section.name().to_owned();
    let title = div()
        .font_family(theme.ui_family())
        .text_size(ScaledText::Sm.size(&theme))
        .font_weight(FontWeight::MEDIUM)
        .text_color(theme.palette(Surface::Window).foreground())
        .child(name);
    let body = body(frame, section, window, cx);
    div()
        .flex()
        .flex_col()
        .gap(spacing::COMFORTABLE)
        .child(title)
        .child(body)
}

fn body(
    frame: &Frame<'_>,
    section: &WebviewSection,
    window: &Window,
    cx: &App,
) -> AnyElement {
    if is_on(frame.records, section.extension()) {
        return slot(frame, section.extension()).into_any_element();
    }
    let selector = format!("webview-off-{}", section.extension());
    div()
        .debug_selector(move || selector)
        .child(note_text(&format!("{} is off", section.name()), window, cx))
        .into_any_element()
}

fn slot(
    frame: &Frame<'_>,
    extension: &str,
) -> impl IntoElement + use<> {
    let selector = format!("webview-slot-{extension}");
    let placement = frame
        .webviews
        .cloned()
        .map(|host| (host, extension.to_owned()));
    div()
        .debug_selector(move || selector)
        .w_full()
        .h(px(SLOT_HEIGHT))
        .child(
            canvas(
                move |bounds, _, _| {
                    if let Some((host, extension)) = &placement {
                        host.place(extension, bounds);
                    }
                },
                |_, (), _, _| {},
            )
            .size_full(),
        )
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Record, RecordFlag};

    use crate::screen::pages::records::test_support::open_extensions;

    fn page_extension(flag: RecordFlag) -> Record {
        Record::new("dw", "Deterministic Workflows").flag(flag)
    }

    #[gpui::test]
    fn the_section_of_an_extension_that_is_on_holds_a_slot_under_its_name(cx: &mut TestAppContext) {
        let (_view, cx) = open_extensions(
            cx,
            "extension-dw",
            vec![page_extension(RecordFlag::new("enabled", "On").on())],
        );
        assert!(cx.debug_bounds("webview-slot-dw").is_some());
        assert!(cx.debug_bounds("webview-off-dw").is_none());
    }

    #[gpui::test]
    fn the_section_of_an_extension_that_is_off_says_so(cx: &mut TestAppContext) {
        let (_view, cx) = open_extensions(
            cx,
            "extension-dw",
            vec![page_extension(RecordFlag::new("enabled", "On"))],
        );
        assert!(cx.debug_bounds("webview-off-dw").is_some());
        assert!(cx.debug_bounds("webview-slot-dw").is_none());
    }
}
