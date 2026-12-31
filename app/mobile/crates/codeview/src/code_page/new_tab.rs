use gpui::{
    AnyElement, Context, InteractiveElement as _, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ideshell::{IDE_MENU, IdeMenuAction};
use panehost::IdeTab;
use ui::{Icon, IconName};

use crate::code_page::CodePage;
use crate::look::line::{Line, PICTURE, heading};

const NAME: &str = "new-tab-page";
const EXTENSIONS: &str = "From extensions";
const PADDING: f32 = 8.0;

impl CodePage {
    pub(super) fn new_tab(
        &self,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let workspace = self.workspace.read(cx);
        let (reopens, tabs) = (workspace.offers_reopening(), workspace.offered_tabs());
        let offered = |action: &&IdeMenuAction| **action != IdeMenuAction::ReopenClosed || reopens;
        let group = |(title, actions): (&'static str, &'static [IdeMenuAction])| {
            let rows = actions.iter().filter(offered);
            let rows: Vec<_> = rows.map(|action| entry(*action, window, cx)).collect();
            (title, rows)
        };
        let rows = tabs.into_iter().map(|tab| extension(tab, window, cx));
        let extensions = (EXTENSIONS, rows.collect());
        let groups = IDE_MENU.into_iter().map(group).chain([extensions]);
        let groups = groups.filter(|(_, rows)| !rows.is_empty());
        let parts = groups.flat_map(|(title, rows)| {
            let title = heading(title.into(), window, cx);
            std::iter::once(title).chain(rows)
        });
        div()
            .id(NAME)
            .flex()
            .flex_col()
            .size_full()
            .px(px(PADDING))
            .overflow_y_scroll()
            .children(parts)
            .into_any_element()
    }
}

fn entry(
    action: IdeMenuAction,
    window: &Window,
    cx: &Context<'_, CodePage>,
) -> AnyElement {
    let picture = Icon::new(action.icon())
        .size(px(PICTURE))
        .into_any_element();
    let id = format!("open {}", id_of(action));
    Line {
        id: id.into(),
        label: action.label().into(),
        picture,
    }
    .draw(window, cx)
    .on_click(cx.listener(move |page, _, _, cx| {
        page.tell(cx, |workspace, cx| workspace.choose(action, cx));
    }))
    .into_any_element()
}

fn extension(
    tab: IdeTab,
    window: &Window,
    cx: &Context<'_, CodePage>,
) -> AnyElement {
    let picture = Icon::new(IconName::PuzzlePiece)
        .size(px(PICTURE))
        .into_any_element();
    let id = format!("open {}.{}", tab.extension, tab.id);
    Line {
        id: id.into(),
        label: tab.title.clone().into(),
        picture,
    }
    .draw(window, cx)
    .on_click(cx.listener(move |page, _, _, cx| page.open_extension(&tab, cx)))
    .into_any_element()
}

const fn id_of(action: IdeMenuAction) -> &'static str {
    match action {
        IdeMenuAction::OpenFile => "open-file",
        IdeMenuAction::NewFile => "new-file",
        IdeMenuAction::Terminal => "terminal",
        IdeMenuAction::Browser => "browser",
        IdeMenuAction::ReopenClosed => "reopen-closed",
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn what_extensions_offer_stands_below_and_opens(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        assert!(
            !screen.is_seen("open reopen-closed"),
            "nothing was closed yet"
        );
        assert_eq!(screen.words_of("open git.diff"), "Diff");
        screen.press("open git.diff");
        assert_eq!(screen.tabs(), ["Diff"]);
    }
}
