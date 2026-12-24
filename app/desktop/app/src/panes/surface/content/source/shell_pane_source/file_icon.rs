use std::rc::Rc;

use ideshell::TabLook;
use layout::PaneInstance;
use sidebar::{FileKind, FileTreeViewSource as _};
use sidebarview::FileGlyph;

use crate::panes::strip::ide::tab::tab_looks;
use crate::panes::surface::content::source::shell_pane_source::{FileIcons, ShellPaneSource};

impl ShellPaneSource {
    pub(crate) fn iconing(
        mut self,
        theme: FileIcons,
    ) -> Self {
        self.icons.0 = theme;
        self
    }

    pub(super) fn file_icon(
        &self,
        instance: &PaneInstance,
        look: TabLook,
    ) -> TabLook {
        if !tab_looks::is_file(instance) {
            return look;
        }
        match FileGlyph::of(
            ((self.icons.0)(), FileKind::File),
            &look.label,
            &self.icons.1,
        ) {
            FileGlyph::Phosphor(icon) => TabLook { icon, ..look },
            FileGlyph::Monochrome(svg) => look.drawn(svg),
            FileGlyph::Colored(svg) => look.drawn(svg),
        }
    }
}

pub(crate) fn icons_of(data: &Rc<store::Store>) -> FileIcons {
    let view = data.view(store::Follower::MAIN);
    Rc::new(move || view.file_tree_view().icons)
}

#[cfg(test)]
mod tests {
    use ideshell::TabLooks as _;
    use protocol::PaneId;
    use sidebar::IconTheme;
    use ui::{IconName, MaterialTable};

    use super::*;
    use crate::panes::strip::tracking::dirty::titles::Titles;
    use crate::panes::surface::browser::browser_bars::BrowserBars;
    use crate::panes::surface::content::source::ide_menu::ide_menu_panes::IdeMenuPanes;
    use crate::panes::surface::content::source::native_panes::NativePanes;
    use crate::panes::surface::kinds::core::serials::Serials;
    use crate::panes::surface::terminals::session::terminal_ids::TerminalIds;
    use crate::system::test_support::idle_terminals;

    fn pane(
        kind: &str,
        state: &str,
    ) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new("p1").unwrap(),
            type_id: protocol::PaneTypeId::new(kind).unwrap(),
            params: protocol::Params::default(),
            state: protocol::PaneState::new(serde_json::from_str(state).unwrap()).unwrap(),
        }
    }

    fn drawn_by(theme: IconTheme) -> ShellPaneSource {
        ShellPaneSource::new(
            Titles::default(),
            Serials::above(&layout::Layout::default()),
            BrowserBars::new(
                crate::panes::surface::browser::browser_ids::BrowserIds::default(),
                async_channel::unbounded().0,
            ),
            NativePanes::new(
                idle_terminals(TerminalIds::default()),
                IdeMenuPanes::new(async_channel::unbounded().0),
                crate::system::test_support::idle_editors(),
                crate::system::test_support::idle_settings(),
            ),
        )
        .iconing(Rc::new(move || theme))
    }

    const TEST_FILE: &str = r#"{"path": "src/pricing.test.ts"}"#;
    const EDITOR: &str = "core.editor";

    enum Drawn {
        Icon(IconName),
        Monochrome(&'static str),
        Colored(&'static str),
    }

    impl Drawn {
        fn look(&self) -> (IconName, Option<String>) {
            match self {
                Self::Icon(icon) => (*icon, None),
                Self::Monochrome(name) => (
                    IconName::FileText,
                    Some(MaterialTable::default().icon_of(name).monochrome()),
                ),
                Self::Colored(name) => (
                    IconName::FileText,
                    Some(MaterialTable::default().icon_of(name).colored().to_owned()),
                ),
            }
        }
    }

    type Case = (&'static str, IconTheme, &'static str, &'static str, Drawn);

    const CASES: [Case; 6] = [
        (
            "material",
            IconTheme::Material,
            EDITOR,
            TEST_FILE,
            Drawn::Monochrome("pricing.test.ts"),
        ),
        (
            "colorful",
            IconTheme::ColorfulMaterial,
            EDITOR,
            TEST_FILE,
            Drawn::Colored("pricing.test.ts"),
        ),
        (
            "untitled",
            IconTheme::Material,
            EDITOR,
            r#"{"untitled": true}"#,
            Drawn::Monochrome("Untitled"),
        ),
        (
            "classic",
            IconTheme::Classic,
            EDITOR,
            TEST_FILE,
            Drawn::Icon(IconName::FileText),
        ),
        (
            "compact",
            IconTheme::Compact,
            EDITOR,
            TEST_FILE,
            Drawn::Icon(IconName::File),
        ),
        (
            "a terminal",
            IconTheme::Material,
            "core.terminal",
            "null",
            Drawn::Icon(IconName::TerminalWindow),
        ),
    ];

    #[test]
    fn a_file_tab_draws_the_glyph_its_icon_theme_draws_in_the_files_tree() {
        for (name, theme, kind, state, drawn) in &CASES {
            let look = drawn_by(*theme).tab_look(&pane(kind, state));
            let artwork = look.artwork.map(|svg| svg.to_string());
            assert_eq!((look.icon, artwork), drawn.look(), "{name}");
        }
    }
}
