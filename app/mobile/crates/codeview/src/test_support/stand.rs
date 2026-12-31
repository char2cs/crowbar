use gpui::{
    AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render, Styled as _, Window,
    div,
};
use stage::Page;

use crate::code_page::CodePage;
use crate::files_page::FilesPage;
use crate::terminal_page::TerminalPage;
use crate::test_support::hole::Hole;
use crate::workspace::Workspace;
use crate::workspace::part::parts::Parts;

pub(crate) struct Stand {
    pub(crate) workspace: Entity<Workspace>,
    pub(crate) page: Page,
    pub(crate) code: Entity<CodePage>,
    pub(crate) files: Entity<FilesPage>,
    pub(crate) chat: Option<Entity<TerminalPage>>,
}

impl Stand {
    pub(crate) fn over(
        (parts, page): (Parts, Page),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let workspace = cx.new(|cx| Workspace::new(parts, window, cx));
        let [in_code, in_files] =
            [Page::Code, Page::Files].map(|page| cx.new(|_| Hole(workspace.clone(), page)));
        Self {
            page,
            code: cx.new(|cx| CodePage::new(workspace.clone(), in_code.into(), cx)),
            files: cx.new(|cx| FilesPage::new(workspace.clone(), in_files.into(), cx)),
            chat: None,
            workspace,
        }
    }
}

impl Render for Stand {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let page = div().size_full();
        match self.page {
            Page::Code => page.child(self.code.clone()),
            Page::Files => page.child(self.files.clone()),
            Page::Thread | Page::Threads => page.children(self.chat.clone()),
        }
    }
}
