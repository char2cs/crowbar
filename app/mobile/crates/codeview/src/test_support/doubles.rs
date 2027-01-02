pub(crate) mod daemon;
pub(crate) mod host;

use std::cell::{Cell, RefCell};
use std::rc::Rc;

use editorview::{ChatReads, FakeDocuments, memory_drafts};
use gpui::Entity;
use layout::Layout;
use ptysession::TerminalSessions;
use terminalview::{ChatHosts, telling_sessions};
use ui::ToastQueue;
use webview::{MockPlatform, ParentWindow};

use crate::test_support::doubles::host::host;
use crate::test_support::work::TestWork;
use crate::workspace::pane::document::saving::standing::Standing;
use crate::workspace::part::choices::Choices;
use crate::workspace::part::parts::{Parts, Standings};

pub(crate) struct Doubles {
    pub(crate) documents: Rc<FakeDocuments>,
    pub(crate) mock: Rc<MockPlatform>,
    pub(crate) offline: Rc<RefCell<Vec<String>>>,
    pub(crate) connecting: Rc<Cell<bool>>,
    sessions: TerminalSessions,
    _runtime: Box<dyn std::any::Any>,
}

impl Doubles {
    pub(crate) fn starting() -> Self {
        Self::over(Rc::default())
    }

    pub(crate) fn over(documents: Rc<FakeDocuments>) -> Self {
        let (heard, _) = async_channel::unbounded();
        let (sessions, runtime) = telling_sessions(heard).expect("sessions start");
        Self {
            documents,
            mock: Rc::new(MockPlatform::default()),
            offline: Rc::default(),
            connecting: Rc::default(),
            sessions,
            _runtime: Box::new(runtime),
        }
    }

    fn standing(&self) -> Standings {
        let (offline, connecting) = (Rc::clone(&self.offline), Rc::clone(&self.connecting));
        Rc::new(move |thread| {
            let is_off = offline.borrow().iter().any(|off| off == thread);
            match (is_off, connecting.get()) {
                (false, _) => Standing::Online,
                (true, true) => Standing::Connecting,
                (true, false) => Standing::Away,
            }
        })
    }

    pub(crate) fn parts(
        &self,
        work: Rc<TestWork>,
        saved: Layout,
        toasts: Entity<ToastQueue>,
    ) -> Parts {
        let nowhere = ChatHosts::new(Rc::new(|_| None), Rc::new(|_| None));
        Parts {
            folder: Rc::clone(&work.folder) as _,
            work,
            documents: Rc::<FakeDocuments>::clone(&self.documents) as _,
            reads: reads(&self.documents),
            drafts: memory_drafts(&self.documents.drafts()),
            terminals: (self.sessions.clone(), nowhere),
            pages: (host(&self.mock), ParentWindow::X11(1)),
            standing: self.standing(),
            toasts,
            choices: Choices::default(),
            shared: "/shared".into(),
            saved,
        }
    }
}

fn reads(documents: &Rc<FakeDocuments>) -> ChatReads {
    let known = Rc::clone(documents);
    ChatReads {
        locks: Rc::new(|_| None),
        workspaces: Rc::new(move |chat| known.knows(chat).then(|| chat.to_owned())),
        listed: Rc::new(|_| true),
        servers: documents.servers().servers(),
    }
}
