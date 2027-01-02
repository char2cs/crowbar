mod asking;
mod files;
mod frames;
mod input;
mod pages;
mod terminals;
mod uploads;

use std::cell::RefCell;
use std::rc::Rc;

use editorview::FakeDocuments;
use gpui::{AppContext as _, Entity, TestAppContext, VisualTestContext, px, size};
use layout::Layout;
use protocol::{PaneId, PaneTypeId, Params};
use sidebar::{ExtensionPanel, FileRow, PanelEntry};
use stage::Page;
use ui::{Theme, ToastPlacement, ToastQueue};

use crate::test_support::doubles::Doubles;
use crate::test_support::folder::{TestFolder, some_files};
use crate::test_support::stand::Stand;
use crate::test_support::start::Start;
use crate::test_support::work::TestWork;
use crate::workspace::Workspace;
use crate::workspace::part::choices::Choices;
use crate::workspace::part::event::Event;
use crate::workspace::part::thread::Thread;

const FIRST: &str = "t1";
const WIDTH: f32 = 402.0;
const HEIGHT: f32 = 874.0;
const FRAMES: usize = 2;
const REM: f32 = 16.0;

pub(crate) struct Screen<'a> {
    pub(crate) documents: Rc<FakeDocuments>,
    pub(crate) work: Rc<TestWork>,
    pub(crate) cx: &'a mut VisualTestContext,
    workspace: Entity<Workspace>,
    stand: Entity<Stand>,
    toasts: Entity<ToastQueue>,
    told: Rc<RefCell<Vec<Event>>>,
    kept: Rc<RefCell<Layout>>,
    doubles: Doubles,
}

impl<'a> Screen<'a> {
    pub(crate) fn open(cx: &'a mut TestAppContext) -> Self {
        Self::of(cx, TestFolder::new(some_files(), Vec::new()))
    }

    pub(crate) fn with_files(
        cx: &'a mut TestAppContext,
        files: Vec<FileRow>,
    ) -> Self {
        Self::of(cx, TestFolder::new(files, Vec::new()))
    }

    pub(crate) fn with_locked_files(cx: &'a mut TestAppContext) -> Self {
        let mut folder = TestFolder::new(some_files(), Vec::new());
        folder.is_locked = true;
        Self::of(cx, folder)
    }

    pub(crate) fn with_panel(cx: &'a mut TestAppContext) -> Self {
        let panel = ExtensionPanel {
            extension: "git".to_owned(),
            panel: "changes".to_owned(),
        };
        let entry = PanelEntry::new(panel, "Changes", "git-diff", "ui/index.html");
        Self::of(cx, TestFolder::new(some_files(), vec![entry]))
    }

    pub(crate) fn with_saved(
        cx: &'a mut TestAppContext,
        saved: Layout,
    ) -> Self {
        let folder = TestFolder::new(some_files(), Vec::new());
        Self::standing(cx, (folder, saved), Page::Code)
    }

    pub(crate) fn started_again(
        cx: &'a mut TestAppContext,
        (documents, saved): (Rc<FakeDocuments>, Layout),
    ) -> Self {
        let start = Start {
            folder: TestFolder::new(some_files(), Vec::new()),
            saved,
            page: Page::Code,
        };
        Self::over(cx, Doubles::over(documents), start)
    }

    pub(crate) fn started_away(
        cx: &'a mut TestAppContext,
        kept: (Rc<FakeDocuments>, Layout),
    ) -> Self {
        let mut screen = Self::started_connecting(cx, kept);
        screen.stay_away();
        screen
    }

    pub(crate) fn started_connecting(
        cx: &'a mut TestAppContext,
        (documents, saved): (Rc<FakeDocuments>, Layout),
    ) -> Self {
        documents.unloading(FIRST);
        let doubles = Doubles::over(documents);
        doubles.connecting.set(true);
        doubles.offline.replace(vec![FIRST.to_owned()]);
        let start = Start {
            folder: TestFolder::new(some_files(), Vec::new()),
            saved,
            page: Page::Code,
        };
        let mut screen = Self::standing_over(cx, doubles, start);
        screen.show(FIRST);
        screen
    }

    pub(crate) fn on_the_chat(cx: &'a mut TestAppContext) -> Self {
        let folder = TestFolder::new(some_files(), Vec::new());
        Self::standing(cx, (folder, Layout::default()), Page::Thread)
    }

    fn of(
        cx: &'a mut TestAppContext,
        folder: TestFolder,
    ) -> Self {
        Self::standing(cx, (folder, Layout::default()), Page::Code)
    }

    fn standing(
        cx: &'a mut TestAppContext,
        (folder, saved): (TestFolder, Layout),
        page: Page,
    ) -> Self {
        let start = Start {
            folder,
            saved,
            page,
        };
        Self::over(cx, Doubles::starting(), start)
    }

    fn over(
        cx: &'a mut TestAppContext,
        doubles: Doubles,
        start: Start,
    ) -> Self {
        let mut screen = Self::standing_over(cx, doubles, start);
        screen.show_thread(FIRST);
        screen
    }

    fn standing_over(
        cx: &'a mut TestAppContext,
        doubles: Doubles,
        start: Start,
    ) -> Self {
        let Start {
            folder,
            saved,
            page,
        } = start;
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        cx.update(editorview::init);
        let toasts = cx.new(|_| ToastQueue::new(ToastPlacement::default()));
        let work = Rc::new(TestWork::within(Rc::new(folder)));
        let parts = doubles.parts(Rc::clone(&work), saved, toasts.clone());
        let (stand, cx) =
            cx.add_window_view(move |window, cx| Stand::over((parts, page), window, cx));
        let workspace = stand.read_with(cx, |stand, _| stand.workspace.clone());
        let told = listening(&workspace, cx);
        let kept = keeping(&workspace, cx);
        cx.update(|window, _| window.activate_window());
        cx.simulate_resize(size(px(WIDTH), px(HEIGHT)));
        let screen = Self {
            documents: Rc::clone(&doubles.documents),
            work,
            cx,
            workspace,
            stand,
            toasts,
            told,
            kept,
            doubles,
        };
        screen
            .workspace
            .update(screen.cx, Workspace::keep_a_chat_ready);
        screen
    }

    pub(crate) fn show_thread(
        &mut self,
        id: &str,
    ) {
        self.documents.loading(id);
        self.show(id);
    }

    fn show(
        &mut self,
        id: &str,
    ) {
        let thread = thread(id);
        self.workspace
            .update(self.cx, |workspace, cx| workspace.show_thread(thread, cx));
        self.settle();
    }

    pub(crate) fn show_thread_said(
        &mut self,
        id: &str,
        empty: Option<bool>,
    ) {
        self.documents.loading(id);
        let thread = Thread {
            empty,
            ..thread(id)
        };
        self.workspace
            .update(self.cx, |workspace, cx| workspace.show_thread(thread, cx));
        self.settle();
    }

    pub(crate) fn show_folder(
        &mut self,
        id: &str,
    ) {
        let kind = PaneTypeId::new(PaneTypeId::FOLDER).unwrap();
        let params = Params::default().with(layout::FOLDER_ID, id).unwrap();
        let folder = Thread {
            page: Some((kind, params)),
            ..thread(id)
        };
        self.workspace
            .update(self.cx, |workspace, cx| workspace.show_thread(folder, cx));
        self.settle();
    }

    pub(crate) fn compose(
        &mut self,
        params: Params,
    ) {
        let draft = thread("draft-1");
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.compose(draft, params, cx);
        });
        self.settle();
    }

    pub(crate) fn params_of(
        &self,
        thread: &str,
    ) -> Option<Params> {
        let workspace = &self.workspace;
        workspace.read_with(self.cx, |workspace, _| workspace.params_of(thread).cloned())
    }

    pub(crate) fn count(
        &self,
        is_it: impl Fn(&Event) -> bool,
    ) -> usize {
        self.told
            .borrow()
            .iter()
            .filter(|event| is_it(event))
            .count()
    }

    pub(crate) fn rows(&self) -> Vec<String> {
        let workspace = &self.workspace;
        let rows = workspace.read_with(self.cx, |workspace, _| workspace.rows());
        rows.into_iter().map(|(_, row)| row).collect()
    }

    pub(crate) fn close_thread(
        &mut self,
        id: &str,
    ) {
        let gone = [id.to_owned()];
        self.workspace
            .update(self.cx, |workspace, cx| workspace.close_threads(&gone, cx));
        self.settle();
    }

    pub(crate) fn choose(
        &mut self,
        choices: Choices,
    ) {
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.follow_choices(choices, cx);
        });
    }

    pub(crate) fn saved(&self) -> Layout {
        self.kept.borrow().clone()
    }

    pub(crate) fn scale_text(
        &mut self,
        scale: f32,
    ) {
        self.cx.update(|window, cx| {
            Theme::app(cx).with_text_scale(scale).install(cx);
            window.set_rem_size(px(REM * scale));
        });
        self.settle();
    }

    pub(crate) fn settle(&mut self) {
        for _ in 0..FRAMES {
            self.cx.run_until_parked();
            self.cx.update(gpui::Window::simulate_next_frame);
            self.cx.update(|window, cx| window.draw(cx).clear(cx));
        }
        self.cx.run_until_parked();
    }

    pub(crate) fn turned(&self) -> Option<Page> {
        let told = self.told.borrow();
        told.iter().rev().find_map(|event| match event {
            Event::Turn(page) => Some(*page),
            _ => None,
        })
    }

    pub(crate) fn turn_to_files(&mut self) {
        self.turn_away(Page::Code);
        self.turn(Page::Files);
    }

    pub(crate) fn turn_to_code(&mut self) {
        self.turn(Page::Code);
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.place(Page::Files, None, cx);
        });
        self.settle();
    }

    pub(crate) fn is_in_sight(
        &mut self,
        pane: &PaneId,
    ) -> bool {
        self.workspace
            .read_with(self.cx, |workspace, _| workspace.is_in_sight(pane))
    }

    pub(crate) fn turn_away(
        &mut self,
        page: Page,
    ) {
        self.turn(Page::Threads);
        self.workspace
            .update(self.cx, |workspace, cx| workspace.place(page, None, cx));
        self.settle();
    }

    fn turn(
        &mut self,
        page: Page,
    ) {
        self.stand.update(self.cx, |stand, cx| {
            stand.page = page;
            cx.notify();
        });
        self.settle();
    }

    pub(crate) fn read<Found>(
        &self,
        find: impl FnOnce(&Workspace) -> Found,
    ) -> Found {
        self.workspace.read_with(self.cx, |desk, _| find(desk))
    }

    pub(crate) fn toasts(&mut self) -> Vec<String> {
        let shown = self.toasts.read_with(self.cx, |toasts, _| toasts.shown());
        shown.into_iter().map(|(_, text)| text).collect()
    }
}

impl Drop for Screen<'_> {
    fn drop(&mut self) {
        self.cx.update(|window, _| window.remove_window());
    }
}

fn thread(id: &str) -> Thread {
    Thread {
        id: id.to_owned(),
        title: "A thread".to_owned(),
        route: "app".to_owned(),
        space: "space".to_owned(),
        host: "Studio".to_owned(),
        page: None,
        empty: None,
    }
}

fn listening(
    workspace: &Entity<Workspace>,
    cx: &mut VisualTestContext,
) -> Rc<RefCell<Vec<Event>>> {
    let told = Rc::new(RefCell::new(Vec::new()));
    let heard = Rc::clone(&told);
    let hear = move |_: Entity<Workspace>, event: &Event, _: &mut gpui::App| {
        heard.borrow_mut().push(event.clone());
    };
    cx.update(|_, cx| cx.subscribe(workspace, hear).detach());
    told
}

fn keeping(
    workspace: &Entity<Workspace>,
    cx: &mut VisualTestContext,
) -> Rc<RefCell<Layout>> {
    let kept = Rc::new(RefCell::new(stored(
        workspace.read_with(cx, |w, _| w.save()),
    )));
    let keeps = Rc::clone(&kept);
    let keep = move |workspace: Entity<Workspace>, event: &Event, cx: &mut gpui::App| {
        keep_a_change((workspace.read(cx), event), &keeps);
    };
    cx.update(|_, cx| cx.subscribe(workspace, keep).detach());
    kept
}

fn keep_a_change(
    (workspace, event): (&Workspace, &Event),
    kept: &RefCell<Layout>,
) {
    if matches!(event, Event::Changed) {
        kept.replace(stored(workspace.save()));
    }
}

fn stored(saved: layout::Result<Vec<u8>>) -> Layout {
    let read = layout::load(&saved.expect("the tabs are written"));
    read.expect("the tabs are read").into_parts().0
}
