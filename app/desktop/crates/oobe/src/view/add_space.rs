use std::time::Duration;

use gpui::{
    AnimationExt as _, App, BoxShadow, Context, Div, FontWeight, InteractiveElement as _,
    IntoElement, ParentElement as _, Pixels, StatefulInteractiveElement as _, Styled as _, Window,
    div, point, px, rgba,
};
use ui::{
    HoverFill, Icon, IconName, Motion, Palette, SPRING, StageAction, StagePanel, Surface, Theme,
};

use super::View;
use crate::chosen_folder::ChosenFolder;
use crate::event::Event;
use crate::look::{
    ADD_SPACE_LABEL, CHANGE_LABEL, CONTINUE_LABEL, SPACE_ABOUT, SPACE_MEMORY, SPACE_TITLE,
};

const ROW_WIDTH: Pixels = px(420.0);
const CORNER: Pixels = px(16.0);
const EMPTY_HEIGHT: Pixels = px(120.0);
const EMPTY_BORDER: Pixels = px(1.5);
const EMPTY_BORDER_STRENGTH: f32 = 0.28;
const EMPTY_GAP: Pixels = px(8.0);
const EMPTY_TEXT: Pixels = px(15.0);
const ROW_GAP: Pixels = px(12.0);
const ROW_ENDS: Pixels = px(14.0);
const ROW_LEFT: Pixels = px(16.0);
const FOLDER_ICON: Pixels = px(22.0);
const NAME_TEXT: Pixels = px(14.0);
const PATH_TEXT: Pixels = px(11.5);
const PATH_LINE: Pixels = px(18.0);
const SHADE: u32 = 0x0000_0059;
const SHADE_DROP: Pixels = px(10.0);
const SHADE_BLUR: Pixels = px(30.0);
const SHADE_SPREAD: Pixels = px(-18.0);
const RING: Pixels = px(1.0);
const APPEAR: Duration = Duration::from_millis(300);

fn row_shadow(palette: &Palette) -> Vec<BoxShadow> {
    let drop = BoxShadow {
        color: rgba(SHADE).into(),
        offset: point(px(0.0), SHADE_DROP),
        blur_radius: SHADE_BLUR,
        spread_radius: SHADE_SPREAD,
        inset: false,
    };
    let ring = BoxShadow {
        color: palette.border(),
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(0.0),
        spread_radius: RING,
        inset: false,
    };
    vec![drop, ring]
}

fn folder_text(
    folder: &ChosenFolder,
    (family, muted): (&'static str, gpui::Hsla),
) -> Div {
    let name = div()
        .text_size(NAME_TEXT)
        .font_weight(FontWeight::BOLD)
        .truncate()
        .child(folder.name.clone());
    let path = div()
        .font_family(family)
        .text_size(PATH_TEXT)
        .line_height(PATH_LINE)
        .text_color(muted)
        .truncate()
        .child(folder.path.clone());
    div()
        .flex()
        .flex_col()
        .flex_1()
        .min_w_0()
        .child(name)
        .child(path)
}

impl View {
    fn empty_space(
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement + use<> {
        let me = cx.entity();
        let palette = Theme::of(cx).palette(Surface::Window);
        let base = div()
            .flex()
            .items_center()
            .justify_center()
            .gap(EMPTY_GAP)
            .w(ROW_WIDTH)
            .h(EMPTY_HEIGHT)
            .rounded(CORNER)
            .border(EMPTY_BORDER)
            .border_dashed()
            .border_color(palette.foreground().opacity(EMPTY_BORDER_STRENGTH))
            .text_size(EMPTY_TEXT)
            .font_weight(FontWeight::MEDIUM)
            .cursor_pointer()
            .child(Icon::new(IconName::Plus).color(palette.foreground()))
            .child(ADD_SPACE_LABEL);
        HoverFill::new("oobe-add-space", palette.accent())
            .apply(base, (window, cx))
            .debug_selector(|| "oobe-add-space".into())
            .on_click(move |_, _, cx| me.update(cx, |_, cx| cx.emit(Event::ChooseFolder)))
    }

    fn chosen_space(
        folder: &ChosenFolder,
        me: gpui::Entity<Self>,
        cx: &App,
    ) -> impl IntoElement + use<> {
        let theme = Theme::of(cx);
        let palette = theme.palette(Surface::Window);
        let change = StageAction::quiet("oobe-change-folder", CHANGE_LABEL)
            .compact()
            .on_press(move |_, cx| me.update(cx, |_, cx| cx.emit(Event::ChooseFolder)));
        let icon = Icon::new(IconName::FolderOpen)
            .size(FOLDER_ICON)
            .color(palette.foreground());
        let row = div()
            .flex()
            .items_center()
            .gap(ROW_GAP)
            .w(ROW_WIDTH)
            .py(ROW_ENDS)
            .pl(ROW_LEFT)
            .pr(ROW_ENDS)
            .rounded(CORNER)
            .bg(palette.background())
            .shadow(row_shadow(&palette))
            .debug_selector(|| "oobe-chosen".into())
            .child(icon)
            .child(folder_text(
                folder,
                (theme.mono_family(), palette.muted_foreground()),
            ))
            .child(change);
        let appear = Motion::of(cx).animation(APPEAR, SPRING);
        row.with_animation("oobe-chosen-appear", appear, |row, shown| {
            row.opacity(shown.min(1.0))
        })
    }

    pub(super) fn add_space(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> StagePanel {
        let body = match &self.folder {
            Some(folder) => Self::chosen_space(folder, cx.entity(), cx).into_any_element(),
            None => Self::empty_space(window, cx).into_any_element(),
        };
        let (me, back) = (cx.entity(), cx.entity());
        let mut proceed = StageAction::primary("oobe-continue", CONTINUE_LABEL)
            .on_press(move |_, cx| me.update(cx, View::advance));
        if !self.addable() {
            proceed = proceed.blocked();
        }
        StagePanel::new(SPACE_TITLE)
            .paragraph(SPACE_ABOUT)
            .paragraph(SPACE_MEMORY)
            .back(move |_, cx| back.update(cx, View::back))
            .body(body)
            .action(proceed)
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;

    use crate::event::Event;
    use crate::screen::Screen;
    use crate::test_support::FakeCheck;
    use crate::view::tests::{choose, events, open, open_adding, press};

    #[gpui::test]
    fn continue_waits_for_a_chosen_folder(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open(cx, Screen::AddSpace, &check);
        let seen = events(&view, cx);
        press(cx, "oobe-continue");
        assert_eq!(seen.borrow().as_slice(), []);
        press(cx, "oobe-add-space");
        assert_eq!(seen.borrow().as_slice(), [Event::ChooseFolder]);
        choose(&view, cx);
        press(cx, "oobe-continue");
        let expected = [Event::ChooseFolder, Event::CreateSpace];
        assert_eq!(seen.borrow().as_slice(), expected);
    }

    #[gpui::test]
    fn a_chosen_folder_can_be_changed_and_waits_while_it_is_added(cx: &mut TestAppContext) {
        let check = Rc::new(FakeCheck::default());
        let (view, cx) = open_adding(cx, (Screen::AddSpace, "/work/acme"), &check);
        let seen = events(&view, cx);
        choose(&view, cx);
        assert_eq!(cx.debug_bounds("oobe-add-space"), None, "replaced");
        press(cx, "oobe-continue");
        press(cx, "oobe-change-folder");
        assert_eq!(seen.borrow().as_slice(), [Event::ChooseFolder]);
    }
}
