pub(crate) mod change;
pub(crate) mod document;
pub(crate) mod page;
pub(crate) mod part;
pub(crate) mod question;
pub(crate) mod tab;
pub(crate) mod terminal;

use std::collections::{BTreeMap, BTreeSet};
use std::rc::Rc;
use std::sync::Arc;

use async_channel::{Receiver, Sender, unbounded};
use editorview::EditorPanes;
use gpui::{AsyncWindowContext, Context, Entity, EventEmitter, Task, WeakEntity, Window};
use layout::{Layout, LayoutHistory};
use panehost::{DirtyPanes, PaneSpec, Serials, Titles};
use protocol::PaneId;
use terminalview::{TerminalIds, TerminalPanes};
use ui::{Theme, ToastQueue};

use crate::terminal_page::TerminalPage;
use crate::workspace::page::pages::Pages;
use crate::workspace::part::choices::Choices;
use crate::workspace::part::event::Event;
use crate::workspace::part::folder::Folder;
use crate::workspace::part::parts::{Parts, Reaches};
use crate::workspace::part::section::Section;
use crate::workspace::part::thread::Thread;
use crate::workspace::question::questions::Questions;

type Serve<T> = fn(&mut Workspace, T, &mut Window, &mut Context<'_, Workspace>);

pub struct Workspace {
    pub(crate) layout: LayoutHistory,
    pub(crate) thread: Option<Thread>,
    pub(crate) section: Section,
    pub(crate) serials: Serials,
    pub(crate) titles: Titles,
    pub(crate) dirty: DirtyPanes,
    pub(crate) editors: EditorPanes,
    pub(crate) ids: TerminalIds,
    pub(crate) terminals: TerminalPanes,
    pub(crate) terminal_pages: BTreeMap<PaneId, Entity<TerminalPage>>,
    pub(crate) typing: Option<WeakEntity<TerminalPage>>,
    pub(crate) claimed: Option<PaneId>,
    pub(crate) pages: Pages,
    pub(crate) questions: Questions,
    pub(crate) closing: BTreeSet<PaneId>,
    pub(crate) waiting: BTreeSet<PaneId>,
    pub(crate) closed: Vec<PaneSpec>,
    pub(crate) folder: Rc<dyn Folder>,
    pub(crate) is_online: Reaches,
    pub(crate) toasts: Entity<ToastQueue>,
    pub(crate) choices: Choices,
    _served: Vec<Task<()>>,
}

impl EventEmitter<Event> for Workspace {}

ui::opaque_debug!(Workspace);

impl Workspace {
    pub fn new(
        parts: Parts,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let ((documents, asked), (sessions, told)) = (unbounded(), unbounded());
        let editors = EditorPanes::new(
            parts.documents,
            parts.reads,
            parts.drafts,
            told_by(documents),
        );
        let ids = TerminalIds::default();
        let terminals = TerminalPanes::new(ids.clone(), parts.terminals, told_by(sessions));
        let pages = Pages::new(parts.pages);
        let choices = parts.choices.wearing(Theme::app(cx));
        terminals.apply(choices.terminal.clone(), cx);
        Self::watch_theme(cx);
        let mut served = pages_served(&pages, window, cx);
        served.push(serve(asked, Self::document_asked, window, cx));
        served.push(serve(told, Self::terminal_asked, window, cx));
        Self {
            serials: Serials::above(&parts.saved),
            layout: LayoutHistory::new(parts.saved),
            thread: None,
            section: Section::default(),
            titles: Titles::default(),
            dirty: DirtyPanes::default(),
            editors,
            ids,
            terminals,
            terminal_pages: BTreeMap::new(),
            typing: None,
            claimed: None,
            pages,
            questions: Questions::default(),
            closing: BTreeSet::new(),
            waiting: BTreeSet::new(),
            closed: Vec::new(),
            folder: parts.folder,
            is_online: parts.is_online,
            toasts: parts.toasts,
            choices,
            _served: served,
        }
    }

    #[must_use]
    pub fn thread(&self) -> Option<&Thread> {
        self.thread.as_ref()
    }

    #[must_use]
    pub fn layout(&self) -> &Layout {
        self.layout.layout()
    }
}

fn pages_served(
    pages: &Pages,
    window: &Window,
    cx: &Context<'_, Workspace>,
) -> Vec<Task<()>> {
    vec![
        serve(pages.host.inbox(), Workspace::page_said, window, cx),
        serve(
            pages.host.menu_asks(),
            Workspace::page_menu_asked,
            window,
            cx,
        ),
        serve(pages.host.notices(), Workspace::page_noticed, window, cx),
    ]
}

fn told_by<T: Send + 'static>(into: Sender<T>) -> Arc<dyn Fn(T) + Send + Sync> {
    Arc::new(move |request| tell(&into, request))
}

fn tell<T>(
    into: &Sender<T>,
    request: T,
) {
    if into.try_send(request).is_err() {
        tracing::debug!("the code page is gone, a request goes unheard");
    }
}

fn serve<T: 'static>(
    from: Receiver<T>,
    how: Serve<T>,
    window: &Window,
    cx: &Context<'_, Workspace>,
) -> Task<()> {
    cx.spawn_in(window, async move |this, cx| {
        serve_all((this, how), from, cx).await;
    })
}

async fn serve_all<T: 'static>(
    (this, how): (WeakEntity<Workspace>, Serve<T>),
    from: Receiver<T>,
    cx: &mut AsyncWindowContext,
) {
    let mut is_there = true;
    while is_there && let Ok(one) = from.recv().await {
        let served = this.update_in(cx, |this, window, cx| how(this, one, window, cx));
        is_there = served.is_ok();
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    fn with_two_tabs(cx: &mut TestAppContext) -> layout::Layout {
        let mut screen = Screen::open(cx);
        for name in ["a.rs", "b.rs"] {
            screen.open_file(name);
        }
        screen.saved()
    }

    #[gpui::test]
    fn the_saved_tabs_stand_there_again(cx: &mut TestAppContext) {
        let saved = with_two_tabs(cx);
        let mut screen = Screen::with_saved(cx, saved);
        assert_eq!(screen.tabs(), ["a.rs", "b.rs"]);
        assert_eq!(screen.selected().as_deref(), Some("b.rs"));
    }
}
