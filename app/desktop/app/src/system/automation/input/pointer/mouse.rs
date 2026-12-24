use gpui::{AnyWindowHandle, App, Bounds, Pixels, Point, Window, point, px};

use crate::system::automation::drive::outcome::Outcome;
use crate::system::automation::input::pointer::click::Click;
use crate::system::automation::input::pointer::drag::Drag;

pub(crate) fn click(
    window: AnyWindowHandle,
    click: &Click,
    cx: &mut App,
) -> Outcome {
    let Some(presses) = click.presses() else {
        return Outcome::failed(format!("{:?} is not a click count", click.count));
    };
    let landed = window.update(cx, |_, window, cx| land(window, (click, presses), cx));
    cx.refresh_windows();
    match landed {
        Ok(Some(())) => Outcome::Done,
        Ok(None) => Outcome::failed(format!("{:?} is not rendered", click.target)),
        Err(error) => Outcome::failed(error),
    }
}

fn land(
    window: &mut Window,
    (click, presses): (&Click, usize),
    cx: &mut App,
) -> Option<()> {
    let at = in_view(window, &click.target, cx)?;
    window.dispatch_event(Click::moved(at), cx);
    for press in 1..=presses {
        window.dispatch_event(click.down(at, press), cx);
        window.dispatch_event(click.up(at, press), cx);
    }
    Some(())
}

fn in_view(
    window: &mut Window,
    target: &str,
    cx: &mut App,
) -> Option<Point<Pixels>> {
    let at = ui::ClickTargets::find(target, window, cx)?;
    let size = window.viewport_size();
    let view = Bounds::new(Point::default(), size);
    if view.contains(&at) {
        return Some(at);
    }
    let beside = at.x < px(0.0) || at.x > size.width;
    if beside {
        return None;
    }
    let middle = point(at.x, size.height / 2.0);
    window.dispatch_event(Click::moved(middle), cx);
    window.dispatch_event(Click::wheel(middle, middle.y - at.y), cx);
    redraw(window, cx);
    let reached = ui::ClickTargets::find(target, window, cx)?;
    view.contains(&reached).then_some(reached)
}

pub(crate) fn drag(
    window: AnyWindowHandle,
    drag: &Drag,
    cx: &mut App,
) -> Outcome {
    let carried = window.update(cx, |_, window, cx| carry(window, drag, cx));
    cx.refresh_windows();
    match carried {
        Ok(Ok(())) => Outcome::Done,
        Ok(Err(missing)) => Outcome::failed(format!("{missing:?} is not rendered")),
        Err(error) => Outcome::failed(error),
    }
}

fn carry<'a>(
    window: &mut Window,
    drag: &'a Drag,
    cx: &mut App,
) -> Result<(), &'a str> {
    let from = ui::ClickTargets::find(&drag.from, window, cx).ok_or(drag.from.as_str())?;
    let to = ui::ClickTargets::find(&drag.to, window, cx).ok_or(drag.to.as_str())?;
    let halfway = Drag::halfway(from, to);
    let steps = [
        Drag::hover(from),
        Drag::press(from),
        Drag::pull(halfway),
        Drag::pull(to),
        Drag::release(to),
    ];
    for step in steps {
        window.dispatch_event(step, cx);
        redraw(window, cx);
    }
    Ok(())
}

pub(crate) fn redraw(
    window: &mut Window,
    cx: &mut App,
) {
    window.refresh();
    window.draw(cx).clear(cx);
}

#[cfg(test)]
mod tests {
    use std::cell::RefCell;
    use std::rc::Rc;

    use gpui::{
        Context, InteractiveElement as _, IntoElement, MouseButton, MouseDownEvent, MouseMoveEvent,
        MouseUpEvent, ParentElement as _, Render, StatefulInteractiveElement as _, Styled as _,
        TestAppContext, div,
    };

    use super::*;
    use crate::system::automation::input::pointer::click_button::ClickButton;

    type Heard = Rc<RefCell<Vec<(MouseButton, usize)>>>;

    struct Pad {
        heard: Heard,
    }

    impl Render for Pad {
        fn render(
            &mut self,
            _: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let button = ui::Button::new("go", "Go");
            div()
                .size_full()
                .flex()
                .items_start()
                .on_any_mouse_down(cx.listener(|pad, event, _, _| pad.record(event)))
                .child(button)
        }
    }

    impl Pad {
        fn record(
            &self,
            event: &MouseDownEvent,
        ) {
            let heard = (event.button, event.click_count);
            self.heard.borrow_mut().push(heard);
        }
    }

    fn open(cx: &mut TestAppContext) -> (AnyWindowHandle, Heard) {
        cx.update(|cx| {
            cx.set_global(ui::Theme::default());
            cx.set_global(ui::Motion::default());
            ui::Modality::install(cx);
        });
        let heard = Heard::default();
        let seen = Rc::clone(&heard);
        let window = cx.add_window(move |_, _| Pad { heard: seen });
        (window.into(), heard)
    }

    fn click_on(
        target: &str,
        button: ClickButton,
        count: Option<u8>,
    ) -> Click {
        Click {
            target: target.into(),
            button,
            count,
        }
    }

    #[gpui::test]
    fn a_click_presses_and_releases_per_count_with_the_button_asked(cx: &mut TestAppContext) {
        let cases = [
            (ClickButton::Left, None, vec![(MouseButton::Left, 1)]),
            (
                ClickButton::Right,
                Some(2),
                vec![(MouseButton::Right, 1), (MouseButton::Right, 2)],
            ),
        ];
        for (button, count, expected) in cases {
            let (window, heard) = open(cx);
            let outcome = cx.update(|cx| click(window, &click_on("go", button, count), cx));
            assert_eq!(outcome, Outcome::Done, "{button:?} {count:?}");
            assert_eq!(*heard.borrow(), expected, "{button:?} {count:?}");
        }
    }

    fn note(
        tall: &mut Tall,
        event: &MouseDownEvent,
    ) {
        let heard = (event.button, event.click_count);
        tall.heard.borrow_mut().push(heard);
    }

    struct Tall {
        heard: Heard,
    }

    impl Render for Tall {
        fn render(
            &mut self,
            window: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let below = window.viewport_size().height * 2.0;
            let pressed = div()
                .on_any_mouse_down(cx.listener(|tall, event, _, _| note(tall, event)))
                .child(ui::Button::new("far", "Far"));
            div()
                .id("tall")
                .size_full()
                .overflow_y_scroll()
                .child(div().h(below))
                .child(pressed)
        }
    }

    #[gpui::test]
    fn a_target_below_the_window_is_scrolled_to_before_it_is_pressed(cx: &mut TestAppContext) {
        cx.update(|cx| {
            cx.set_global(ui::Theme::default());
            cx.set_global(ui::Motion::default());
            ui::Modality::install(cx);
        });
        let heard = Heard::default();
        let seen = Rc::clone(&heard);
        let window = cx.add_window(move |_, _| Tall { heard: seen });
        let wanted = click_on("far", ClickButton::Left, None);
        let outcome = cx.update(|cx| click(window.into(), &wanted, cx));
        assert_eq!(outcome, Outcome::Done);
        assert_eq!(*heard.borrow(), [(MouseButton::Left, 1)]);
    }

    struct Aside {
        heard: Heard,
    }

    impl Render for Aside {
        fn render(
            &mut self,
            window: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let beyond = window.viewport_size().width * 2.0;
            let outside = div().absolute().left(beyond);
            div()
                .size_full()
                .on_any_mouse_down(cx.listener(|aside, event, _, _| aside.record(event)))
                .child(outside.child(ui::Button::new("aside", "Aside")))
        }
    }

    impl Aside {
        fn record(
            &self,
            event: &MouseDownEvent,
        ) {
            let heard = (event.button, event.click_count);
            self.heard.borrow_mut().push(heard);
        }
    }

    #[gpui::test]
    fn a_target_beside_the_window_is_not_pressed_and_not_reported_pressed(cx: &mut TestAppContext) {
        cx.update(|cx| {
            cx.set_global(ui::Theme::default());
            cx.set_global(ui::Motion::default());
            ui::Modality::install(cx);
        });
        let heard = Heard::default();
        let seen = Rc::clone(&heard);
        let window = cx.add_window(move |_, _| Aside { heard: seen });
        let wanted = click_on("aside", ClickButton::Left, None);
        let outcome = cx.update(|cx| click(window.into(), &wanted, cx));
        assert_eq!(outcome, Outcome::failed("\"aside\" is not rendered"));
        assert!(heard.borrow().is_empty(), "nothing pressed");
    }

    #[gpui::test]
    fn a_click_that_cannot_land_is_an_error_naming_the_id_or_the_count(cx: &mut TestAppContext) {
        let cases = [
            ("missing", None, "\"missing\" is not rendered"),
            ("go", Some(3), "Some(3) is not a click count"),
            ("go", Some(0), "Some(0) is not a click count"),
        ];
        let (window, heard) = open(cx);
        for (target, count, message) in cases {
            let outcome =
                cx.update(|cx| click(window, &click_on(target, ClickButton::Left, count), cx));
            assert_eq!(outcome, Outcome::failed(message), "{target} {count:?}");
        }
        assert!(heard.borrow().is_empty(), "nothing pressed");
    }

    type Trail = Rc<RefCell<Vec<&'static str>>>;

    struct Lane {
        trail: Trail,
    }

    impl Render for Lane {
        fn render(
            &mut self,
            _: &mut Window,
            cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div()
                .size_full()
                .flex()
                .items_start()
                .on_mouse_move(cx.listener(|lane, event, _, _| lane.moved(event)))
                .on_any_mouse_down(cx.listener(|lane, _: &MouseDownEvent, _, _| lane.note("down")))
                .on_mouse_up(
                    MouseButton::Left,
                    cx.listener(|lane, _: &MouseUpEvent, _, _| lane.note("up")),
                )
                .child(ui::Button::new("a", "A"))
                .child(ui::Button::new("b", "B"))
        }
    }

    impl Lane {
        fn note(
            &self,
            what: &'static str,
        ) {
            self.trail.borrow_mut().push(what);
        }

        fn moved(
            &self,
            event: &MouseMoveEvent,
        ) {
            let held = event.pressed_button == Some(MouseButton::Left);
            self.note(["hover", "pull"][usize::from(held)]);
        }
    }

    fn drag_between(
        from: &str,
        to: &str,
    ) -> Drag {
        Drag {
            from: from.into(),
            to: to.into(),
        }
    }

    #[gpui::test]
    fn a_drag_presses_on_the_first_pulls_across_and_releases_on_the_second(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| {
            cx.set_global(ui::Theme::default());
            cx.set_global(ui::Motion::default());
            ui::Modality::install(cx);
        });
        let trail = Trail::default();
        let seen = Rc::clone(&trail);
        let window = cx.add_window(move |_, _| Lane { trail: seen });
        let outcome = cx.update(|cx| drag(window.into(), &drag_between("a", "b"), cx));
        assert_eq!(outcome, Outcome::Done);
        assert_eq!(
            *trail.borrow(),
            ["hover", "down", "pull", "pull", "up"].as_slice()
        );
    }

    #[gpui::test]
    fn a_drag_with_an_end_that_is_not_rendered_is_an_error_naming_it(cx: &mut TestAppContext) {
        let (window, heard) = open(cx);
        let cases = [("go", "missing", "missing"), ("missing", "go", "missing")];
        for (from, to, named) in cases {
            let outcome = cx.update(|cx| drag(window, &drag_between(from, to), cx));
            assert_eq!(
                outcome,
                Outcome::failed(format!("{named:?} is not rendered")),
                "{from} {to}"
            );
        }
        assert!(heard.borrow().is_empty(), "nothing pressed");
    }
}
