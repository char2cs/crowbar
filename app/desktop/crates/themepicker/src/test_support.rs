use std::cell::RefCell;
use std::rc::Rc;
use std::time::Duration;

use gpui::{
    App, Entity, Modifiers, MouseButton, Pixels, Point, TestAppContext, VisualTestContext, point,
    px,
};
use gradient::{Backing, SpaceTheme};

use crate::custom_colors::ColorEntry;
use crate::picker_event::PickerEvent;
use crate::picker_setup::PickerSetup;
use crate::theme_picker::PickerMemory;
use crate::theme_picker::ThemePicker;

const SETTLED: Duration = Duration::from_secs(1);

pub(crate) struct Opened<'a> {
    pub(crate) picker: Entity<ThemePicker>,
    pub(crate) window: &'a mut VisualTestContext,
    heard: Rc<RefCell<Vec<PickerEvent>>>,
}

fn hear(
    picker: &Entity<ThemePicker>,
    heard: Rc<RefCell<Vec<PickerEvent>>>,
    cx: &mut App,
) {
    cx.subscribe(picker, move |_, event: &PickerEvent, _| {
        heard.borrow_mut().push(event.clone());
    })
    .detach();
}

pub(crate) fn open(
    cx: &mut TestAppContext,
    theme: SpaceTheme,
) -> Opened<'_> {
    open_with(cx, theme, ColorEntry::Chooser)
}

pub(crate) fn open_with(
    cx: &mut TestAppContext,
    theme: SpaceTheme,
    entry: ColorEntry,
) -> Opened<'_> {
    hosted(cx, theme, (entry, PickerMemory::default()))
}

pub(crate) fn reopen(
    cx: &mut TestAppContext,
    memory: PickerMemory,
) -> Opened<'_> {
    hosted(cx, SpaceTheme::default(), (ColorEntry::Chooser, memory))
}

fn hosted(
    cx: &mut TestAppContext,
    theme: SpaceTheme,
    (entry, memory): (ColorEntry, PickerMemory),
) -> Opened<'_> {
    cx.update(|cx| ui::init(cx).expect("fonts"));
    let setup = PickerSetup::new(Backing::Opaque, entry);
    let (picker, window) = cx.add_window_view(|_, cx| ThemePicker::new(theme, (setup, memory), cx));
    let heard = Rc::new(RefCell::new(Vec::new()));
    window.update(|_, cx| hear(&picker, Rc::clone(&heard), cx));
    window.run_until_parked();
    Opened {
        picker,
        window,
        heard,
    }
}

pub(crate) fn dots(count: usize) -> SpaceTheme {
    let mut theme = SpaceTheme::default();
    (0..count).for_each(|index| match index {
        0 => theme.field_mut().place(gradient::Point::new(300.0, 171.0)),
        _ => theme.field_mut().add(),
    });
    theme
}

impl Opened<'_> {
    pub(crate) fn theme(&self) -> SpaceTheme {
        self.picker
            .read_with(self.window, |picker, _| picker.theme().clone())
    }

    pub(crate) fn primary(&self) -> Option<(f64, f64)> {
        let at = self.theme().field().dots().first()?.at();
        let rounded = |length: f64| (length * 1000.0).round() / 1000.0;
        Some((rounded(at.x()), rounded(at.y())))
    }

    pub(crate) fn colors(&self) -> Vec<[u8; 3]> {
        let theme = self.theme();
        theme
            .field()
            .dots()
            .iter()
            .map(|dot| dot.color().channels())
            .collect()
    }

    pub(crate) fn ticks(&self) -> usize {
        let events = self.events();
        let ticks = events.iter().filter(|event| **event == PickerEvent::Tick);
        ticks.count()
    }

    pub(crate) fn events(&self) -> Vec<PickerEvent> {
        self.heard.take()
    }

    pub(crate) fn settle(&mut self) {
        self.window.executor().advance_clock(SETTLED);
        self.window.update(|window, _| window.refresh());
        self.window.run_until_parked();
    }

    pub(crate) fn center(
        &mut self,
        selector: &'static str,
    ) -> Point<Pixels> {
        let bounds = self.window.debug_bounds(selector);
        bounds.expect(selector).center()
    }

    pub(crate) fn in_field(
        &mut self,
        x: f32,
        y: f32,
    ) -> Point<Pixels> {
        let field = self.window.debug_bounds("theme-field").expect("a field");
        field.origin + point(px(x), px(y))
    }

    pub(crate) fn click_at(
        &mut self,
        at: Point<Pixels>,
    ) {
        self.window.simulate_click(at, Modifiers::none());
        self.settle();
    }

    pub(crate) fn click(
        &mut self,
        selector: &'static str,
    ) {
        let at = self.center(selector);
        self.click_at(at);
    }

    pub(crate) fn press(
        &mut self,
        at: Point<Pixels>,
        button: MouseButton,
    ) {
        self.window
            .simulate_mouse_down(at, button, Modifiers::none());
    }

    pub(crate) fn drag_to(
        &mut self,
        at: Point<Pixels>,
    ) {
        self.window
            .simulate_mouse_move(at, MouseButton::Left, Modifiers::none());
    }

    pub(crate) fn release(
        &mut self,
        at: Point<Pixels>,
        button: MouseButton,
    ) {
        self.window.simulate_mouse_up(at, button, Modifiers::none());
        self.settle();
    }
}
