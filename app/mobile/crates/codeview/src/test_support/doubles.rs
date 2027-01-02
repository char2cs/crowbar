pub(crate) mod daemon;
pub(crate) mod host;

use std::cell::RefCell;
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
use crate::workspace::part::choices::Choices;
use crate::workspace::part::parts::Parts;

pub(crate) struct Doubles {
    pub(crate) documents: Rc<FakeDocuments>,
    pub(crate) mock: Rc<MockPlatform>,
    pub(crate) offline: Rc<RefCell<Vec<String>>>,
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
            sessions,
            _runtime: Box::new(runtime),
        }
    }

    pub(crate) fn parts(
        &self,
        work: Rc<TestWork>,
        saved: Layout,
        toasts: Entity<ToastQueue>,
    ) -> Parts {
        let nowhere = ChatHosts::new(Rc::new(|_| None), Rc::new(|_| None));
        let offline = Rc::clone(&self.offline);
        Parts {
            folder: Rc::clone(&work.folder) as _,
            work,
            documents: Rc::<FakeDocuments>::clone(&self.documents) as _,
            reads: reads(&self.documents),
            drafts: memory_drafts(&self.documents.drafts()),
            terminals: (self.sessions.clone(), nowhere),
            pages: (host(&self.mock), ParentWindow::X11(1)),
            is_online: Rc::new(move |thread| !offline.borrow().iter().any(|off| off == thread)),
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
