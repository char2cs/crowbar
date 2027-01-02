mod events;
mod fingers;
mod glide;
mod place;
mod rise;
pub(crate) mod stroke;
mod threads_body;

use std::rc::Rc;

use gpui::{App, AppContext as _, Context, Entity};
use sidebar::{ProjectId, RowId};
use stage::Page;
use stageview::{Body, Filling, StageView};
use threadview::{Parts, View};
use ui::ToastQueue;

use crate::phone::route::Route;
use crate::phone::shown::phone_view::threads::threads_body::ThreadsBody;
use crate::phone::shown::phone_view::work::Work;
use crate::phone::shown::ports::Ports;

pub(crate) fn threads(
    ports: &Ports,
    (toasts, work): (&Entity<ToastQueue>, &Work),
    cx: &mut App,
) -> Entity<View> {
    let executor = cx.background_executor().clone();
    let parts = Parts {
        data: Rc::clone(&ports.places),
        commands: Rc::clone(&ports.sink),
        extensions: Rc::clone(&ports.extensions),
        folders: Rc::clone(&ports.folders),
        opened: work.opened(),
        clock: Rc::new(move || executor.now()),
        toasts: toasts.clone(),
    };
    cx.new(|cx| View::new(parts, cx))
}

pub(crate) fn back_at(
    route: &Route,
    threads: Entity<View>,
    cx: &mut App,
) -> Entity<View> {
    if let Some(path) = rows(route) {
        threads.update(cx, |view, cx| view.open_path(path, cx));
    }
    threads
}

pub(crate) fn put_on(
    stage: &mut StageView,
    threads: &Entity<View>,
    cx: &mut Context<'_, StageView>,
) {
    let filling = Filling {
        header: None,
        body: Body::Levels(Rc::new(ThreadsBody(threads.clone()))),
        ..Filling::default()
    };
    stage.fill(Page::Threads, filling, cx);
}

pub(crate) fn level_of(
    route: &Route,
    threads: &View,
) -> u16 {
    let depth = route.path().and(threads.path());
    let deepest = depth.map_or(0, |(_, rows)| rows.len());
    let deepest = u16::try_from(deepest).unwrap_or(u16::MAX);
    route.level().min(deepest)
}

fn rows(route: &Route) -> Option<(ProjectId, Vec<RowId>)> {
    let (space, path) = route.path()?;
    let rows = path.iter().map(|row| row.as_str().into());
    Some((space.into(), rows.collect()))
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn the_folder_that_was_open_is_open_again(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.walk(("inv", vec!["demo".to_owned(), "folder".to_owned()]));
        route.stand_at(Page::Threads, 2);
        let mut opened = open(cx, (route.clone(), px(402.0)));
        assert_eq!(opened.part_label("title"), "Experiments");
        assert_eq!(opened.route(), route);
        route.walk(("inv", Vec::new()));
        let mut opened = open(cx, (route, px(402.0)));
        assert_eq!(opened.standing(), (Page::Threads, 0), "no path, no page");
    }
}
