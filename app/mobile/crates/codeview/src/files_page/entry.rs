use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, Context, InteractiveElement as _, IntoElement as _, ParentElement as _,
    SharedString, StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{
    ClickTarget as _, Icon, IconName, PartRole, PartState, Pose, ReadPart, Readable as _, Surface,
    Theme, touch_wash,
};

use crate::files_page::FilesPage;
use crate::workspace::part::section::Section;

const HEIGHT: f32 = 44.0;
const CORNERS: f32 = 22.0;
const PICTURE: f32 = 20.0;

pub(super) struct Entry {
    pub(super) section: Section,
    pub(super) id: SharedString,
    pub(super) title: SharedString,
    pub(super) icons: (IconName, IconName),
}

impl Entry {
    pub(super) fn draw(
        self,
        pose: Pose,
        window: &Window,
        cx: &Context<'_, FilesPage>,
    ) -> AnyElement {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let Self {
            section,
            id,
            title,
            icons,
        } = self;
        let (plain, filled) = icons;
        let icon = match pose {
            Pose::On => filled,
            Pose::Off => plain,
        };
        let is_shown = pose == Pose::On;
        let chosen = is_shown.then_some(PartState::Selected);
        div()
            .id(id.clone())
            .relative()
            .flex()
            .flex_1()
            .items_center()
            .justify_center()
            .h(px(HEIGHT))
            .rounded(px(CORNERS))
            .when(is_shown, |it| it.bg(palette.card()).shadow_sm())
            .click_target()
            .child(touch_wash(palette.accent(), px(CORNERS)))
            .child(
                Icon::new(icon)
                    .size(px(PICTURE))
                    .color(palette.foreground()),
            )
            .readable(ReadPart::new(id, title, PartRole::Tab).in_state(chosen))
            .on_click(cx.listener(move |this, _, _, cx| {
                let section = section.clone();
                this.tell(cx, |workspace, cx| workspace.show_section(section, cx));
            }))
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn an_entry_can_be_hit_and_says_that_it_is_chosen(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.turn_to_files();
        assert_eq!(screen.selected().as_deref(), Some("Files"));
        screen.press("section git.changes");
        assert_eq!(screen.selected().as_deref(), Some("Changes"));
        assert!(screen.frame_of("section files").height >= 44.0);
    }
}
