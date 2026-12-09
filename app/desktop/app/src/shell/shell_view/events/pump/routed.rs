use gpui::{Context, Window};

use crate::shell::shell_state::host::seat::Seat;
use crate::shell::shell_view::ShellView;

pub(super) type Step<V, T> = fn(&mut V, T, &mut Window, &mut Context<'_, V>);
pub(super) type Locate<T> = fn(&ShellView, &T) -> Seat;
pub(super) type Route<T> = (Locate<T>, Step<ShellView, T>);

type Job<T> = (T, Step<ShellView, T>);

fn step_in<T>(
    shell: &gpui::Entity<ShellView>,
    job: Job<T>,
    window: &mut Window,
    cx: &mut gpui::App,
) {
    let (item, step) = job;
    shell.update(cx, |view, cx| step(view, item, window, cx));
}

pub(super) const fn in_main<T>(
    _: &ShellView,
    _: &T,
) -> Seat {
    Seat::Main
}

pub(super) async fn routed<T: 'static>(
    source: async_channel::Receiver<T>,
    this: gpui::WeakEntity<ShellView>,
    cx: &mut gpui::AsyncApp,
    route: Route<T>,
) {
    while located(&source, &this, cx, route).await {}
}

async fn located<T: 'static>(
    source: &async_channel::Receiver<T>,
    this: &gpui::WeakEntity<ShellView>,
    cx: &mut gpui::AsyncApp,
    route: Route<T>,
) -> bool {
    let Ok(item) = source.recv().await else {
        return false;
    };
    cx.update(|cx| run_located(this, item, route, cx))
}

fn run_located<T>(
    this: &gpui::WeakEntity<ShellView>,
    item: T,
    route: Route<T>,
    cx: &mut gpui::App,
) -> bool {
    let Some(shell) = this.upgrade() else {
        return false;
    };
    let (locate, step) = route;
    let view = shell.read(cx);
    let window = view.window_of_seat(locate(view, &item));
    let ran = window.update(cx, |_, window, cx| {
        step_in(&shell, (item, step), window, cx);
    });
    if let Err(error) = ran {
        tracing::warn!(%error, "a request found no window to run in");
    }
    true
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{TestAppContext, WindowId};

    use super::*;
    use crate::shell::shell_view::pips::test_support::{float, tabs, with_two_tabs};

    type Seen = Box<dyn FnOnce(WindowId)>;

    fn floating(
        shell: &ShellView,
        _: &Seen,
    ) -> Seat {
        let tab = shell.state.layout().floating().next();
        tab.map_or(Seat::Main, Seat::Pinned)
    }

    fn record(
        _: &mut ShellView,
        seen: Seen,
        window: &mut Window,
        _: &mut Context<'_, ShellView>,
    ) {
        seen(window.window_handle().window_id());
    }

    #[gpui::test]
    fn an_item_runs_in_the_window_of_the_seat_its_locator_names(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let (sender, receiver) = async_channel::unbounded();
        let seen = Rc::new(Cell::new(None));
        let heard = Rc::clone(&seen);
        let tell: Seen = Box::new(move |id| heard.set(Some(id)));
        assert!(sender.try_send(tell).is_ok(), "queued");
        drop(sender);
        let route: Route<Seen> = (floating, record);
        opened.shell.update(&mut opened.window, |_, cx| {
            cx.spawn(async move |this, cx| routed(receiver, this, cx, route).await)
                .detach();
        });
        pip.run_until_parked();
        let own = pip.update(|window, _| window.window_handle().window_id());
        assert_eq!(seen.get(), Some(own));
    }
}
