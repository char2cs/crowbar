use gpui::{InteractiveElement as _, IntoElement, ParentElement as _, div};
use settings::{EXTENSION_RECORDS, PageId, Record};
use ui::{Button, ButtonSize, ButtonVariant};

use crate::frame::{Frame, element_id};
use crate::interaction::Intent;
use crate::screen::pages::records::extension_state::page_of;

pub(crate) fn settings_link(
    frame: &Frame<'_>,
    (source, record): (&str, &Record),
) -> Option<impl IntoElement + use<>> {
    (source == EXTENSION_RECORDS).then(|| {
        let selector = format!("extension-settings-{}", record.id());
        let button = Button::new(element_id("extension-settings", record.id()), "Settings")
            .variant(ButtonVariant::Outline)
            .size(ButtonSize::Sm)
            .on_click(
                frame
                    .sink
                    .send(Intent::Select(PageId::new(page_of(record.id())))),
            );
        div().debug_selector(move || selector).child(button)
    })
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::Record;

    use crate::screen::pages::records::test_support::open_extensions;

    #[gpui::test]
    fn an_extension_row_opens_its_page_from_the_settings_button(cx: &mut TestAppContext) {
        let listed = vec![Record::new("git", "Git"), Record::new("dw", "Workflows")];
        let (view, cx) = open_extensions(cx, "extensions", listed);
        let button = cx.debug_bounds("extension-settings-dw").unwrap();
        cx.simulate_click(button.center(), gpui::Modifiers::none());
        let page = view.read_with(cx, |view, _| {
            view.state.page().map(|page| page.id().to_string())
        });
        assert_eq!(page.as_deref(), Some("extension-dw"));
    }
}
