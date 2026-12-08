use gpui::{App, AsyncApp, WindowId};

pub(crate) fn quit_with_window(
    cx: &App,
    main: WindowId,
    quit: impl Fn(&mut App) + 'static,
) {
    cx.on_window_closed(move |cx, closed| {
        (closed == main).then(|| quit(cx));
    })
    .detach();
}

pub(crate) fn stop_on_quit(
    cx: &App,
    stop: impl Fn() + 'static,
) {
    cx.on_app_quit(move |_| {
        stop();
        std::future::ready(())
    })
    .detach();
}

pub(crate) fn quit_when_asked(
    cx: &App,
    asked: async_channel::Receiver<()>,
    quit: impl Fn(&mut App) + 'static,
) {
    cx.spawn(async move |cx| once_asked(asked, quit, cx).await)
        .detach();
}

async fn once_asked(
    asked: async_channel::Receiver<()>,
    quit: impl Fn(&mut App),
    cx: &mut AsyncApp,
) {
    if asked.recv().await.is_ok() {
        cx.update(|cx| quit(cx));
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::TestAppContext;

    use super::*;

    fn close(
        window: gpui::WindowHandle<gpui::Empty>,
        cx: &mut TestAppContext,
    ) {
        let removed = cx.update(|cx| window.update(cx, |_, window, _| window.remove_window()));
        removed.unwrap();
        cx.run_until_parked();
    }

    #[gpui::test]
    fn the_app_quits_when_its_main_window_closes_even_with_floating_ones_left(
        cx: &mut TestAppContext
    ) {
        let quits = Rc::new(Cell::new(0));
        let heard = Rc::clone(&quits);
        let main = cx.add_window(|_, _| gpui::Empty);
        let floating = cx.add_window(|_, _| gpui::Empty);
        let id = main.window_id();
        cx.update(|cx| quit_with_window(cx, id, move |_| heard.set(heard.get() + 1)));
        close(floating, cx);
        assert_eq!(quits.get(), 0, "a floating window closed");
        close(main, cx);
        assert_eq!(quits.get(), 1, "the main window closed");
    }

    fn counter() -> (Rc<Cell<u32>>, impl Fn() + 'static) {
        let count = Rc::new(Cell::new(0));
        let heard = Rc::clone(&count);
        (count, move || heard.set(heard.get() + 1))
    }

    #[gpui::test]
    fn however_the_app_quits_the_stop_is_done_before_the_quit_returns(cx: &mut TestAppContext) {
        let (stops, stop) = counter();
        cx.update(|cx| stop_on_quit(cx, stop));
        assert_eq!(stops.get(), 0, "still running");
        cx.update(App::shutdown);
        assert_eq!(stops.get(), 1);
    }

    #[gpui::test]
    fn the_app_quits_when_asked_from_outside_and_not_when_the_asker_is_gone(
        cx: &mut TestAppContext
    ) {
        for (asks, expected) in [(true, 1), (false, 0)] {
            let (quits, quit) = counter();
            let (ask, asked) = async_channel::bounded(1);
            cx.update(|cx| quit_when_asked(cx, asked, move |_| quit()));
            cx.run_until_parked();
            assert_eq!(quits.get(), 0, "not yet asked");
            asks.then(|| ask.try_send(()).unwrap());
            drop(ask);
            cx.run_until_parked();
            assert_eq!(quits.get(), expected, "asks={asks}");
        }
    }
}
