use gpui::{AnyElement, App, Window};
use protocol::PaneId;

use crate::panes::strip::ide::tab::tab_looks;
use crate::panes::strip::tracking::dirty::dirty_panes::DirtyPanes;
use crate::panes::strip::tracking::dirty::titles::Titles;
use crate::panes::surface::browser::browser_bars::BrowserBars;
use crate::panes::surface::content::source::native_panes::NativePanes;
use crate::panes::surface::kinds::core::serials::Serials;

pub(crate) mod chat_name;
pub(crate) mod file_icon;
pub(crate) mod floating_source;
pub(crate) mod pane_chrome;
mod pane_detach;
mod read_only;

pub(crate) type ChatGlyphs = std::rc::Rc<dyn Fn(&str) -> Option<String>>;
type ChatNames = std::rc::Rc<dyn Fn(&str) -> Option<String>>;
use crate::panes::surface::editor::chat::chat_locks::ChatLocks;
type FileIcons = std::rc::Rc<dyn Fn() -> sidebar::IconTheme>;
pub(crate) type PanePreviews = std::rc::Rc<dyn Fn(&PaneId, &App) -> Option<AnyElement>>;

pub(crate) struct ShellPaneSource {
    titles: Titles,
    serials: Serials,
    bars: BrowserBars,
    native: NativePanes,
    dirty: DirtyPanes,
    glyphs: ChatGlyphs,
    names: ChatNames,
    locks: ChatLocks,
    icons: (FileIcons, std::rc::Rc<ui::MaterialTable>),
    previews: PanePreviews,
    joined: pane_chrome::JoinedCorners,
}

impl ShellPaneSource {
    pub(crate) fn new(
        titles: Titles,
        serials: Serials,
        bars: BrowserBars,
        native: NativePanes,
    ) -> Self {
        Self {
            titles,
            serials,
            bars,
            native,
            dirty: DirtyPanes::default(),
            glyphs: std::rc::Rc::new(|_| None),
            names: std::rc::Rc::new(|_| None),
            locks: std::rc::Rc::new(|_| None),
            icons: (
                std::rc::Rc::new(sidebar::IconTheme::default),
                std::rc::Rc::default(),
            ),
            previews: std::rc::Rc::new(|_, _| None),
            joined: std::rc::Rc::new(|_| (0.0, 0.0)),
        }
    }

    pub(crate) fn drawing(
        mut self,
        glyphs: ChatGlyphs,
    ) -> Self {
        self.glyphs = glyphs;
        self
    }

    pub(crate) fn marking(
        mut self,
        dirty: DirtyPanes,
    ) -> Self {
        self.dirty = dirty;
        self
    }

    pub(crate) fn native(&self) -> &NativePanes {
        &self.native
    }

    pub(crate) fn bars(&self) -> &BrowserBars {
        &self.bars
    }
}

impl layoutview::PaneContent for ShellPaneSource {
    fn content(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> AnyElement {
        self.native.content(pane, window, cx)
    }

    fn is_native(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.native.is_native(pane)
    }

    fn empty_editor(
        &self,
        chat: &PaneId,
        _window: &mut Window,
        _cx: &mut App,
    ) -> AnyElement {
        self.native.empty_editor(chat)
    }
}

ui::opaque_debug!(ShellPaneSource);

impl panehost::PaneKinds for ShellPaneSource {
    fn kind_of(
        &self,
        pane: &PaneId,
    ) -> Option<panehost::PaneKind> {
        self.native.editors().kind_of(pane)
    }

    fn read_only_reason(
        &self,
        instance: &layout::PaneInstance,
    ) -> Option<String> {
        self.locked(instance)
    }
}

impl ideshell::TabLooks for ShellPaneSource {
    fn tab_look(
        &self,
        instance: &layout::PaneInstance,
    ) -> ideshell::TabLook {
        let title = self.chat_name(instance).or_else(|| {
            self.titles
                .get(&instance.pane_id)
                .map(|title| title.to_string())
        });
        let mut look = self.file_icon(instance, tab_looks::tab_look(instance, title.as_deref()));
        if let Some(artwork) = tab_looks::chat_of(instance).and_then(|chat| (self.glyphs)(chat)) {
            look = look.drawn(artwork);
        }
        if let Some(reason) = self.locked(instance) {
            look = look.read_only(reason);
        }
        if self.dirty.contains(&instance.pane_id) {
            return look.unsaved();
        }
        look
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
    use crate::system::test_support::idle_terminals;

    fn no_bars() -> BrowserBars {
        BrowserBars::new(
            crate::panes::surface::browser::browser_ids::BrowserIds::default(),
            async_channel::unbounded().0,
        )
    }

    enum Edit {
        Type,
        Save,
    }

    impl Edit {
        fn apply(
            &self,
            dirty: &DirtyPanes,
            pane: &PaneId,
        ) {
            match self {
                Self::Type => dirty.mark(pane.clone()),
                Self::Save => dirty.clear(pane),
            }
        }
    }

    struct Case {
        name: &'static str,
        edit: Edit,
        marked: bool,
    }

    const CASES: [Case; 3] = [
        Case {
            name: "saved",
            edit: Edit::Save,
            marked: false,
        },
        Case {
            name: "edited",
            edit: Edit::Type,
            marked: true,
        },
        Case {
            name: "saved again",
            edit: Edit::Save,
            marked: false,
        },
    ];

    #[test]
    fn a_chat_tab_draws_its_provider_s_artwork_once_it_is_known_and_other_tabs_never_do() {
        use ideshell::TabLooks as _;
        const MARK: &str = "<svg/>";
        let source = ShellPaneSource::new(
            Titles::default(),
            Serials::above(&layout::Layout::default()),
            no_bars(),
            NativePanes::new(
                idle_terminals(TerminalIds::default()),
                IdeMenuPanes::new(async_channel::unbounded().0),
                crate::system::test_support::idle_editors(),
                crate::system::test_support::idle_settings(),
            ),
        )
        .drawing(std::rc::Rc::new(|chat| {
            (chat == "c1").then(|| MARK.to_owned())
        }));
        let pane = |kind: &str, thread: &str| layout::PaneInstance {
            pane_id: PaneId::new("p1").unwrap(),
            type_id: protocol::PaneTypeId::new(kind).unwrap(),
            params: protocol::Params::default()
                .with("threadId", thread)
                .unwrap(),
            state: protocol::PaneState::default(),
        };
        let cases = [
            ("core.chat", "c1", Some(MARK)),
            ("core.chat", "c2", None),
            ("core.terminal", "c1", None),
        ];
        for (kind, thread, artwork) in cases {
            let look = source.tab_look(&pane(kind, thread));
            let drawn = look.artwork.map(|svg| svg.to_string());
            assert_eq!(drawn.as_deref(), artwork, "{kind} {thread}");
        }
    }

    #[test]
    fn a_tab_is_marked_exactly_while_its_pane_has_unsaved_work() {
        use ideshell::TabLooks as _;
        let dirty = DirtyPanes::default();
        let source = ShellPaneSource::new(
            Titles::default(),
            Serials::above(&layout::Layout::default()),
            no_bars(),
            NativePanes::new(
                idle_terminals(TerminalIds::default()),
                IdeMenuPanes::new(async_channel::unbounded().0),
                crate::system::test_support::idle_editors(),
                crate::system::test_support::idle_settings(),
            ),
        )
        .marking(dirty.clone());
        let pane = PaneId::new("p1").unwrap();
        let instance = layout::PaneInstance {
            pane_id: pane.clone(),
            type_id: protocol::PaneTypeId::new("core.terminal").unwrap(),
            params: protocol::Params::default(),
            state: protocol::PaneState::default(),
        };
        for case in &CASES {
            case.edit.apply(&dirty, &pane);
            let look = source.tab_look(&instance);
            assert_eq!(look.dirty, case.marked, "{}", case.name);
        }
    }
}
