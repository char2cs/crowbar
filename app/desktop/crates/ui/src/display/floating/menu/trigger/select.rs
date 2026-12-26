use std::rc::Rc;

use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, ElementId, FocusHandle, FontWeight, Hsla, InteractiveElement, IntoElement, ParentElement,
    Pixels, RenderOnce, SharedString, Styled, Window, div, px,
};

use crate::display::floating::menu::menu_item::MenuAction;
use crate::display::floating::menu::menu_item::MenuItem;
use crate::display::floating::menu::trigger::dropdown_menu::DropdownMenu;
use crate::foundation::ClickTarget as _;
use crate::foundation::ControlScale;
use crate::foundation::Icon;
use crate::foundation::IconName;
use crate::foundation::IndexHandler;
use crate::foundation::Palette;
use crate::foundation::Pose;
use crate::foundation::Surface;
use crate::foundation::Theme;
use crate::foundation::design::tokens::space::spacing;
use crate::foundation::opaque_debug;

const STANDARD_HEIGHT: f32 = 32.0;
const COMPACT_HEIGHT: f32 = 28.0;
const CARET_OPACITY: f32 = 0.8;
const PLACEHOLDER_OPACITY: f32 = 0.72;

#[derive(IntoElement)]
pub struct Select {
    id: ElementId,
    options: Rc<dyn OptionList>,
    selected: Option<usize>,
    placeholder: SharedString,
    width: Pixels,
    fills: bool,
    shrinks: bool,
    height: Pixels,
    look: SelectLook,
    surface: Surface,
    on_change: Option<IndexHandler>,
}

mod option_list;
mod ring;
mod select_look;
mod style;

pub use option_list::OptionList;
use select_look::SelectLook;

impl Select {
    pub fn new(
        id: impl Into<ElementId>,
        options: Vec<SharedString>,
        selected: Option<usize>,
    ) -> Self {
        Self::listed(id, options, selected)
    }

    pub fn listed(
        id: impl Into<ElementId>,
        options: impl OptionList + 'static,
        selected: Option<usize>,
    ) -> Self {
        Self {
            id: id.into(),
            options: Rc::new(options),
            selected,
            placeholder: SharedString::default(),
            width: SelectLook::default().min_width(),
            fills: false,
            shrinks: false,
            height: px(STANDARD_HEIGHT),
            look: SelectLook::default(),
            surface: Surface::default(),
            on_change: None,
        }
    }

    #[must_use]
    pub fn on(
        mut self,
        surface: Surface,
    ) -> Self {
        self.surface = surface;
        self
    }

    #[must_use]
    pub fn on_change(
        mut self,
        handler: impl Fn(usize, &mut Window, &mut App) + 'static,
    ) -> Self {
        self.on_change = Some(Rc::new(handler));
        self
    }
}

impl Select {
    fn trigger(
        &self,
        theme: Theme,
        breakpoint: ControlScale,
        focus: (&FocusHandle, Pose),
    ) -> gpui::Stateful<gpui::Div> {
        let palette = &theme.palette(self.surface);
        let look = self.look;
        let (label, color) = self.shown(palette);
        let trigger = div()
            .id((self.id.clone(), "trigger"))
            .flex()
            .items_center()
            .justify_between()
            .gap(spacing::STEP_2)
            .when(self.fills, Styled::w_full)
            .when(!self.fills, |trigger| trigger.w(self.width))
            .min_w(look.min_width())
            .when(self.shrinks, |trigger| trigger.min_w_0().max_w_full())
            .min_h(look.height(self.height, breakpoint))
            .px(look.padding())
            .rounded(look.radius())
            .border_1()
            .border_color(palette.input())
            .bg(look.fill(theme.appearance(), palette))
            .text_size(look.text(breakpoint))
            .font_family(theme.ui_family())
            .font_weight(FontWeight::NORMAL)
            .text_color(color)
            .cursor_pointer()
            .shadow(look.shadow())
            .child(div().flex_1().min_w_0().truncate().child(label))
            .child(caret(look.icon(breakpoint), palette));
        ring::focusable(trigger, focus, palette.ring()).click_target()
    }

    fn shown(
        &self,
        palette: &Palette,
    ) -> (SharedString, Hsla) {
        match self.selected.and_then(|index| self.options.label(index)) {
            Some(label) => (label, palette.foreground()),
            None => (
                self.placeholder.clone(),
                palette.muted_foreground().opacity(PLACEHOLDER_OPACITY),
            ),
        }
    }

    fn items(&self) -> impl Fn(&App) -> Rc<[MenuItem]> + 'static {
        let options = Rc::clone(&self.options);
        let (selected, handler) = (self.selected, self.on_change.clone());
        move |_| {
            let labels =
                (0..options.count()).filter_map(|index| Some((index, options.label(index)?)));
            labels
                .map(|(index, label)| item(index, label, selected, handler.clone()))
                .collect()
        }
    }
}

fn item(
    index: usize,
    label: SharedString,
    selected: Option<usize>,
    handler: Option<IndexHandler>,
) -> MenuItem {
    let action = MenuAction::new(label, move |window, cx| {
        forward(handler.as_ref(), index, window, cx);
    });
    if selected == Some(index) {
        return MenuItem::Action(action.checked());
    }
    MenuItem::Action(action)
}

fn forward(
    handler: Option<&IndexHandler>,
    index: usize,
    window: &mut Window,
    cx: &mut App,
) {
    if let Some(handler) = handler {
        handler(index, window, cx);
    }
}

fn caret(
    size: Pixels,
    palette: &Palette,
) -> Icon {
    Icon::new(IconName::CaretUpDown)
        .size(size)
        .color(palette.foreground().opacity(CARET_OPACITY))
}

impl RenderOnce for Select {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let breakpoint = ControlScale::of(window);
        let focus = window.use_keyed_state((self.id.clone(), "trigger-focus"), cx, |_, cx| {
            cx.focus_handle()
        });
        let focus = focus.read(cx).clone();
        let rung = Pose::from(crate::Modality::rings(&focus, window, cx));
        let trigger = self.trigger(Theme::of(window, cx), breakpoint, (&focus, rung));
        let items = self.items();
        DropdownMenu::lazy(self.id, trigger, items).trigger_focus(focus)
    }
}

opaque_debug!(Select);

#[cfg(test)]
mod tests {
    use std::cell::Cell;

    use gpui::{Modifiers, TestAppContext, point};

    use super::*;
    use crate::testing::test_support::menus::answering;
    use crate::testing::test_support::probe::{measure, open};

    const FAMILIES: usize = 800;

    struct Counted {
        read: Rc<Cell<usize>>,
    }

    impl Counted {
        fn reading(read: &Rc<Cell<usize>>) -> Self {
            Self {
                read: Rc::clone(read),
            }
        }
    }

    impl OptionList for Counted {
        fn count(&self) -> usize {
            FAMILIES
        }

        fn label(
            &self,
            index: usize,
        ) -> Option<SharedString> {
            self.read.set(self.read.get() + 1);
            Some(format!("Family {index}").into())
        }
    }

    fn options() -> Vec<SharedString> {
        vec!["System".into(), "Light".into(), "Dark".into()]
    }

    #[gpui::test]
    fn default_width_is_one_hundred_forty_four(cx: &mut TestAppContext) {
        let bounds = measure(cx, |_, _| {
            Select::new("s", options(), None).placeholder("Choose")
        });
        assert_eq!(f32::from(bounds.size.width), 144.0);
    }

    #[gpui::test]
    fn a_narrower_width_still_keeps_the_trigger_one_hundred_forty_four_wide(
        cx: &mut TestAppContext
    ) {
        let bounds = measure(cx, |_, _| {
            Select::new("s", options(), Some(0)).width(px(112.0))
        });
        assert_eq!(f32::from(bounds.size.width), 144.0);
    }

    #[gpui::test]
    fn a_closed_select_reads_only_its_selected_label(cx: &mut TestAppContext) {
        let (read, drawn) = (Rc::new(Cell::new(0)), Rc::new(Cell::new(0)));
        let (counted, frames) = (Rc::clone(&read), Rc::clone(&drawn));
        let cx = open(cx, move |_, _| {
            frames.set(frames.get() + 1);
            Select::listed("s", Counted::reading(&counted), Some(7))
        });
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        assert!(drawn.get() >= 2, "drawn again");
        assert_eq!(read.get(), drawn.get(), "one label per frame");
    }

    #[gpui::test]
    fn opening_a_select_lists_every_option_once_and_marks_the_selected(cx: &mut TestAppContext) {
        let read = Rc::new(Cell::new(0));
        let counted = Rc::clone(&read);
        let asked = answering(cx, Some(vec![3]));
        let picked = Rc::new(Cell::new(None));
        let heard = Rc::clone(&picked);
        let cx = open(cx, move |_, _| {
            let heard = Rc::clone(&heard);
            Select::listed("s", Counted::reading(&counted), Some(7))
                .on_change(move |index, _, _| heard.set(Some(index)))
        });
        read.set(0);
        cx.simulate_click(point(px(10.0), px(10.0)), Modifiers::none());
        cx.run_until_parked();
        let entries = asked
            .borrow()
            .first()
            .map(|request| request.entries.clone());
        let entries = entries.unwrap_or_default();
        assert_eq!(entries.len(), FAMILIES);
        let marked: Vec<usize> = entries
            .iter()
            .enumerate()
            .filter(|(_, entry)| matches!(entry, crate::NativeEntry::Item { checked: true, .. }))
            .map(|(at, _)| at)
            .collect();
        assert_eq!(marked, vec![7]);
        assert_eq!(picked.get(), Some(3));
    }
}
