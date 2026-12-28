use gpui::{AnyElement, IntoElement as _};
use settings::{EXTENSION_RECORDS, TitleControl};
use ui::ButtonSize;

use crate::frame::Frame;
use crate::screen::pages::block::spec_button;
use crate::screen::pages::records::extension_state::listed;
use crate::screen::pages::records::flag_switch;

pub(crate) fn title_control(
    frame: &Frame<'_>,
    control: &TitleControl,
) -> Option<AnyElement> {
    match control {
        TitleControl::Button(spec) => {
            Some(spec_button(frame, spec, ButtonSize::Slim).into_any_element())
        },
        TitleControl::ExtensionSwitch(extension) => {
            let record = listed(frame.records, extension)?;
            let flag = record.flags().first()?;
            Some(flag_switch(frame.sink, (EXTENSION_RECORDS, &record), flag).into_any_element())
        },
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, px};
    use settings::{EXTENSION_RECORDS, Record, RecordCommand, RecordFlag};

    use crate::screen::pages::records::test_support::open_extension_page;
    use crate::test_support::open;

    #[gpui::test]
    fn the_agents_title_holds_the_add_button_at_the_end_of_the_column(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "providers");
        let add = cx.debug_bounds("button-Add agent…").unwrap();
        let title = cx.debug_bounds("page-title").unwrap();
        let column = cx.debug_bounds("settings-page-providers").unwrap();
        assert_eq!(add.right(), column.right());
        assert_eq!(add.center().y, title.center().y);
        assert_eq!(add.size.height, px(28.0));
        cx.simulate_click(add.center(), Modifiers::none());
        assert_eq!(harness.backend.invoked(), ["agents.uploadDescriptor"]);
    }

    #[gpui::test]
    fn an_extension_is_switched_from_its_title_and_an_unreviewed_one_has_no_switch(
        cx: &mut TestAppContext
    ) {
        let on = Record::new("git", "Git").flag(RecordFlag::new("enabled", "Enabled").on());
        let (harness, cx) = open_extension_page(cx, "extension-git", vec![on]);
        let switch = cx.debug_bounds("flag-git-enabled").unwrap();
        let column = cx.debug_bounds("settings-page-extension-git").unwrap();
        assert_eq!(switch.right(), column.right());
        cx.simulate_click(switch.center(), Modifiers::none());
        let off = RecordCommand::SetFlag {
            flag: "enabled".to_owned(),
            on: false,
        };
        let sent = (EXTENSION_RECORDS.to_owned(), "git".to_owned(), off);
        assert_eq!(harness.backend.commands(), [sent]);
        let unreviewed = vec![Record::new("git", "Git")];
        let (_harness, cx) = open_extension_page(cx, "extension-git", unreviewed);
        assert!(cx.debug_bounds("page-title").is_some());
        assert!(cx.debug_bounds("page-control").is_none());
    }
}
