pub(crate) mod act;
pub(crate) mod carry;
pub(crate) mod draw;
pub(crate) mod event;
pub(crate) mod parts;
pub(crate) mod spot;
pub(crate) mod stand;

use std::collections::HashMap;
use std::rc::Rc;

use gpui::{AppContext as _, Context, Entity, EventEmitter, ScrollHandle, Task};
use sheet::Alert;
use sidebar::{ProjectId, RowId, Sink, Tree};
use stage::{Gesture, Slide, Spring};
use store::extensions::{ModalRun, ModalRunner};
use ui::{Rotation, TextInput, TextInputStyle, ToastQueue};

use crate::ask::asked::Asked;
use crate::ask::browse::Browse;
use crate::catalog::clock::Clock;
use crate::catalog::extensions::Extensions;
use crate::catalog::folders::Folders;
use crate::catalog::shelf::Shelf;
use crate::look::along::along;
use crate::look::sights::Sights;
use crate::page::Page;
use crate::page::roster::Roster;
use crate::page::search::finder::Finder;
use crate::view::carry::carried::Carried;
use crate::view::carry::parting::Parting;
use crate::view::event::Event;
use crate::view::parts::{Opened, Parts};
use crate::view::spot::Spot;
use crate::view::stand::Stand;

pub struct View {
    shelf: Shelf,
    commands: Rc<dyn Sink>,
    extensions: Rc<dyn Extensions>,
    folders: Rc<dyn Folders>,
    opened: Opened,
    clock: Rc<dyn Clock>,
    toasts: Entity<ToastQueue>,
    tree: Tree,
    stand: Stand,
    path: Vec<RowId>,
    path_in: Option<ProjectId>,
    spaces: Slide,
    rosters: HashMap<ProjectId, Roster>,
    scrolls: HashMap<Spot, ScrollHandle>,
    lots: HashMap<ProjectId, ScrollHandle>,
    pages: HashMap<Spot, Rc<Page>>,
    sights: Sights,
    asked: Option<(Asked, Alert)>,
    browse: Option<Browse>,
    pictured: Option<ProjectId>,
    dialogs: ModalRunner,
    dialog: Option<ModalRun>,
    carried: Option<Carried>,
    landing: Option<Parting>,
    dropped: Option<Parting>,
    finder: Finder,
    follows: Option<Gesture>,
    keyboard: f32,
    rotation: Rotation,
    pub(crate) turn: Option<Task<()>>,
}

impl EventEmitter<Event> for View {}

impl std::fmt::Debug for View {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("View")
            .field("path", &self.path)
            .field("stand", &self.stand)
            .finish_non_exhaustive()
    }
}

impl View {
    pub fn new(
        parts: Parts,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let field = cx.new(|cx| TextInput::new("Search threads", cx).style(TextInputStyle::Touch));
        let typed = cx.subscribe(&field, Self::typed);
        let (shelf, now) = (Shelf::new(parts.data), parts.clock.now());
        let at = along(shelf.at());
        Self {
            shelf,
            commands: parts.commands,
            extensions: parts.extensions,
            folders: parts.folders,
            opened: parts.opened,
            clock: parts.clock,
            toasts: parts.toasts,
            tree: Tree::default(),
            stand: Stand::default(),
            path: Vec::new(),
            path_in: None,
            spaces: Slide::resting(at, Spring::Page),
            rosters: HashMap::new(),
            scrolls: HashMap::new(),
            lots: HashMap::new(),
            pages: HashMap::new(),
            sights: Sights::default(),
            asked: None,
            browse: None,
            pictured: None,
            dialogs: ModalRunner::default(),
            dialog: None,
            carried: None,
            landing: None,
            dropped: None,
            finder: Finder::new(field, typed),
            follows: None,
            keyboard: 0.0,
            rotation: Rotation::new(now),
            turn: None,
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{
        Modifiers, ScrollDelta, ScrollEvent, ScrollSource, TestAppContext, TouchPhase, point, px,
    };
    use sidebar::{HostState, Row};

    use super::*;
    use crate::test_support::rows::{home, thread};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    const MANY: usize = 1000;
    const BUILT: usize = 30;

    fn one_space(rows: Vec<Row>) -> Shell {
        Shell::new(vec![(project("here", "home"), rows)])
    }

    #[gpui::test]
    fn a_tree_is_walked_three_levels_down_and_back_up(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx, one_space(home()));
        assert_eq!(
            screen.ids("row"),
            ["home crowbar", "home ideas", "home locks"]
        );
        assert_eq!(
            screen.element("row home crowbar").value.as_deref(),
            Some("4 threads")
        );
        screen.press("row home crowbar");
        assert_eq!(
            screen.ids("row"),
            [
                "main", "drafts", "stops", "later", "release", "notes", "old"
            ]
            .map(|id| format!("home {id}"))
        );
        assert_eq!(screen.element("title").value.as_deref(), Some("home"));
        screen.press("row home later");
        assert_eq!(screen.ids("row"), ["home dark"]);
        assert_eq!(
            screen.element("title").value.as_deref(),
            Some("home/crowbar/main")
        );
        screen.press("row home dark");
        let opened = Event::OpenThread {
            space: ProjectId::from("home"),
            row: RowId::from("dark"),
        };
        assert_eq!(screen.told.borrow().last(), Some(&opened));
        screen.press("back");
        screen.press("back");
        assert_eq!(
            screen.ids("row"),
            ["home crowbar", "home ideas", "home locks"]
        );
    }

    #[gpui::test]
    fn of_a_thousand_threads_only_those_on_the_screen_are_built(cx: &mut TestAppContext) {
        let rows = (0..MANY).map(|at| thread(&format!("t{at}"), 0, "Sync"));
        let mut screen = Screen::open(cx, one_space(rows.collect()));
        let built = |screen: &mut Screen<'_>| {
            screen
                .view
                .update(screen.cx, |view, _| view.sights.built().len())
        };
        assert!(built(&mut screen) < BUILT);
        assert_eq!(
            screen.ids("row").first().map(String::as_str),
            Some("home t0")
        );
        let at = point(px(200.0), px(400.0));
        screen.cx.simulate_event(ScrollEvent {
            position: at,
            delta: ScrollDelta::Pixels(point(px(0.0), px(-27_000.0))),
            modifiers: Modifiers::default(),
            touch_phase: TouchPhase::Moved,
            source: ScrollSource::Touch,
        });
        screen.draw();
        assert!(built(&mut screen) < BUILT);
        assert_eq!(
            screen.ids("row").first().map(String::as_str),
            Some("home t500")
        );
        let reach = screen.view.update(screen.cx, |view, _| view.reach(at));
        assert!((reach.before - 27_000.0).abs() < 1.0, "{reach:?}");
        assert!(reach.after > 1.0);
    }

    #[gpui::test]
    fn what_was_read_stays_in_place_when_the_computer_is_lost(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx, one_space(home()));
        let row = screen.element("row home crowbar").frame;
        screen.shell.is(HostState::Down);
        screen.refresh();
        assert_eq!(screen.notes(), [] as [String; 0]);
        assert_eq!(screen.element("row home crowbar").frame, row);
    }

    #[gpui::test]
    fn a_computer_that_is_not_called_again_is_said_above_what_was_read(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx, one_space(home()));
        screen.shell.is(HostState::NotAvailable);
        screen.refresh();
        assert_eq!(screen.notes(), ["here can't be reached."]);
        assert_eq!(screen.ids("row").len(), 3);
        screen.press("press retry-host");
        let retried = sidebar::Command::RetryHost(sidebar::HostId::from("here"));
        assert_eq!(*screen.shell.sent.borrow(), [retried]);
    }

    #[gpui::test]
    fn an_empty_place_says_what_can_be_done(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx, one_space(Vec::new()));
        assert_eq!(
            screen.element("note 0").label,
            "Start a thread or add a repository."
        );
        screen.shell.spaces.borrow_mut().clear();
        screen.refresh();
        assert_eq!(screen.element("press new-space").label, "New space");
        screen.shell.is(HostState::Down);
        screen.refresh();
        assert_eq!(screen.element("title").value.as_deref(), Some("Offline"));
    }
}
