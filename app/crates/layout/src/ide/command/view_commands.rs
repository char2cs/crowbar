use protocol::PaneId;

use crate::error::{Error, Result};
use crate::ide::command::pin_commands::group_of;
use crate::ide::pane_group::ide_spread::IdeSpread;
use crate::ide::presentation::editor_view::EditorView;
use crate::layout::Layout;
use crate::layout::command::{Command, pane_commands};
use crate::layout::tree::edge::Edge;

const WHOLE_PERCENT: u8 = 100;

pub(crate) fn execute(
    layout: &mut Layout,
    command: Command,
) -> Result<()> {
    match command {
        Command::SetEditorView { pane, view } => set_editor_view(layout, &pane, view),
        Command::PlaceIde { pane, edge, view } => place_ide(layout, &pane, (edge, view)),
        Command::PeekIde { pane, edge } => peek_ide(layout, &pane, Some(edge)),
        Command::UnpeekIde { pane } => peek_ide(layout, &pane, None),
        Command::ResizeChat { pane, share } => resize_chat(layout, &pane, share),
        Command::ShowIdeMenu { pane } => show_ide_menu(layout, &pane),
        Command::SetIdeDefaults {
            pane,
            page_share,
            narrow,
        } => set_ide_defaults(layout, &pane, (page_share, narrow)),
        _ => Ok(()),
    }
}

fn set_editor_view(
    layout: &mut Layout,
    pane: &PaneId,
    view: EditorView,
) -> Result<()> {
    peek_ide(layout, pane, None)?;
    match view {
        EditorView::Closed => close_ide(layout, pane),
        EditorView::Open => open_ide(layout, pane, IdeSpread::Beside),
        EditorView::Cover => cover_chat(layout, pane),
    }
}

fn place_ide(
    layout: &mut Layout,
    pane: &PaneId,
    (edge, view): (Edge, EditorView),
) -> Result<()> {
    group_of(layout, pane)?.ide_edge = Some(edge);
    set_editor_view(layout, pane, view)
}

fn peek_ide(
    layout: &mut Layout,
    pane: &PaneId,
    edge: Option<Edge>,
) -> Result<()> {
    group_of(layout, pane)?.peeked = edge;
    Ok(())
}

fn close_ide(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<()> {
    let chat = chat_of(layout, pane)?;
    group_of(layout, pane)?.editor_open = false;
    pane_commands::focus(layout, &chat)
}

fn open_ide(
    layout: &mut Layout,
    pane: &PaneId,
    spread: IdeSpread,
) -> Result<()> {
    let group = group_of(layout, pane)?;
    group.editor_open = true;
    group.spread = spread;
    Ok(())
}

fn cover_chat(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<()> {
    open_ide(layout, pane, IdeSpread::Cover)?;
    let Some(tab) = group_of(layout, pane)?.active.clone() else {
        return show_ide_menu(layout, pane);
    };
    pane_commands::focus(layout, &tab)
}

fn chat_of(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<PaneId> {
    let chat = group_of(layout, pane)?.chat.clone();
    chat.ok_or_else(|| Error::NotAChat(pane.clone()))
}

fn resize_chat(
    layout: &mut Layout,
    pane: &PaneId,
    share: f32,
) -> Result<()> {
    group_of(layout, pane)?.chat_share = Some(share);
    Ok(())
}

fn set_ide_defaults(
    layout: &mut Layout,
    pane: &PaneId,
    (page_share, narrow): (Option<u8>, Option<Edge>),
) -> Result<()> {
    let share = page_share.map(fraction).transpose()?;
    let group = group_of(layout, pane)?;
    group.page_share = share;
    group.narrow_edge = narrow;
    Ok(())
}

fn fraction(percent: u8) -> Result<f32> {
    let leaves_room = (1..WHOLE_PERCENT).contains(&percent);
    leaves_room
        .then(|| f32::from(percent) / f32::from(WHOLE_PERCENT))
        .ok_or(Error::PageShare(percent))
}

fn show_ide_menu(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<()> {
    let chat = chat_of(layout, pane)?;
    pane_commands::focus(layout, &chat)?;
    group_of(layout, &chat)?.show_ide_menu();
    Ok(())
}

#[cfg(test)]
mod tests {
    use crate::error::Error;
    use crate::ide::pane_group::{DEFAULT_CHAT_SHARE, PaneGroup};
    use crate::ide::presentation::Presentation;
    use crate::ide::presentation::editor_view::EditorView;
    use crate::ide::presentation::sidebar_side::SidebarSide;
    use crate::identity::tab_id::TabId;
    use crate::layout::Layout;
    use crate::layout::command::Command;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::stored::model::{load, store};
    use crate::layout::tree::edge::Edge;
    use crate::layout::tree::geometry::rect::Rect;
    use crate::test_support::layout_fixtures::{add, chat, instance, layout, open};
    use crate::test_support::tab_fixtures::id;

    const AREA: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 1200.0,
        height: 800.0,
    };

    fn set(view: EditorView) -> Command {
        let pane = id("a");
        Command::SetEditorView { pane, view }
    }

    fn toggled(steps: &[EditorView]) -> Presentation {
        let mut layout = layout(vec![add(1), open(1, chat("a", "c1"))]);
        for command in steps.iter().map(|view| set(*view)) {
            layout.apply(command).unwrap();
        }
        let tab = layout.tab(TabId(1)).unwrap();
        let group = tab.group_of(&id("a")).unwrap();
        Presentation::of(group, AREA, SidebarSide::Left)
    }

    #[test]
    fn opening_the_editor_shows_an_empty_editor_beside_the_chat_and_closing_it_hides_it() {
        let cases = [
            ("a chat alone fills its group", vec![], false),
            ("opened, the editor shows", vec![EditorView::Open], true),
            (
                "closed again, it hides",
                vec![EditorView::Open, EditorView::Closed],
                false,
            ),
        ];
        for (name, steps, editor) in cases {
            let shown = toggled(&steps);
            assert_eq!(shown.editor.is_some(), editor, "{name}");
            assert!(shown.chat.is_some(), "{name}: the chat stays");
        }
    }

    #[test]
    fn closing_the_editor_on_the_ide_menu_leaves_only_the_chat_showing() {
        let open_tab = open(1, instance("b"));
        let mut layout = layout(vec![add(1), open(1, chat("a", "c1")), open_tab]);
        let pane = id("a");
        layout.apply(Command::ShowIdeMenu { pane }).unwrap();
        layout.apply(set(EditorView::Closed)).unwrap();
        let group = layout.tab(TabId(1)).unwrap().group_of(&id("a")).unwrap();
        let shown = Presentation::of(group, AREA, SidebarSide::Left);
        assert!(shown.chat.is_some(), "the chat shows");
        assert_eq!(shown.editor, None, "no blank editor stays behind");
    }

    #[test]
    fn a_resized_chat_takes_that_share_of_its_group_beside_the_editor() {
        let mut layout = layout(vec![add(1), open(1, chat("a", "c1"))]);
        layout.apply(set(EditorView::Open)).unwrap();
        let command = Command::ResizeChat {
            pane: id("a"),
            share: 0.6,
        };
        layout.apply(command).unwrap();
        let group = layout.tab(TabId(1)).unwrap().group_of(&id("a")).unwrap();
        let shown = Presentation::of(group, AREA, SidebarSide::Left);
        let sash = shown.sash.expect("the chat shows beside the editor");
        let room = sash.x - AREA.x;
        assert!((room - 716.4).abs() < 0.1, "{room}");
    }

    #[test]
    fn placing_the_ide_keeps_its_edge_and_sets_its_view_in_one_step() {
        let cases = [EditorView::Open, EditorView::Cover, EditorView::Closed];
        for view in cases {
            assert_eq!(placed(view), (Edge::Top, view), "{view:?}");
        }
    }

    fn placed(view: EditorView) -> (Edge, EditorView) {
        let mut layout = layout(vec![add(1), open(1, chat("a", "c1"))]);
        let pane = id("a");
        let edge = Edge::Top;
        let command = Command::PlaceIde { pane, edge, view };
        layout.apply(command).unwrap();
        let group = layout.tab(TabId(1)).unwrap().group_of(&id("a")).unwrap();
        let edge = group.ide_edge_in(AREA, SidebarSide::Left);
        (edge, EditorView::of(group))
    }

    #[test]
    fn a_peeked_ide_shows_and_unpeeking_leaves_the_hidden_one_as_it_was() {
        let mut layout = layout(vec![add(1), open(1, chat("a", "c1"))]);
        layout.apply(set(EditorView::Cover)).unwrap();
        layout.apply(set(EditorView::Closed)).unwrap();
        let hidden = layout.clone();
        let (pane, edge) = (id("a"), Edge::Top);
        layout.apply(Command::PeekIde { pane, edge }).unwrap();
        let group = layout.tab(TabId(1)).unwrap().group_of(&id("a")).unwrap();
        let shown = Presentation::of(group, AREA, SidebarSide::Left);
        assert!(shown.editor.is_some(), "on screen while peeked");
        assert_eq!(group.ide_edge_in(AREA, SidebarSide::Left), Edge::Top);
        layout.apply(Command::UnpeekIde { pane: id("a") }).unwrap();
        assert_eq!(layout, hidden);
    }

    #[test]
    fn an_unknown_pane_is_refused() {
        let mut layout = layout(vec![add(1), open(1, chat("a", "c1"))]);
        let command = Command::SetEditorView {
            pane: id("zz"),
            view: EditorView::Open,
        };
        assert_eq!(layout.apply(command), Err(Error::PaneNotFound(id("zz"))));
    }

    fn defaults(
        page_share: Option<u8>,
        narrow: Option<Edge>,
    ) -> Command {
        Command::SetIdeDefaults {
            pane: id("a"),
            page_share,
            narrow,
        }
    }

    fn page(commands: Vec<Command>) -> Layout {
        let mut layout = layout(vec![add(1), open(1, chat("a", "c-a"))]);
        for command in commands {
            layout.apply(command).unwrap();
        }
        layout
    }

    fn sized(width: f32) -> Rect {
        Rect {
            width,
            height: 600.0,
            ..AREA
        }
    }

    fn group_of(layout: &Layout) -> &PaneGroup {
        layout.tab(TabId(1)).unwrap().group_of(&id("a")).unwrap()
    }

    fn resize(share: f32) -> Command {
        Command::ResizeChat {
            pane: id("a"),
            share,
        }
    }

    #[test]
    fn a_page_keeps_the_share_it_asks_for_until_one_is_dragged() {
        let cases = [
            ("unasked", vec![], DEFAULT_CHAT_SHARE),
            ("asked", vec![defaults(Some(60), None)], 0.6),
            ("the least", vec![defaults(Some(1), None)], 0.01),
            ("the most", vec![defaults(Some(99), None)], 0.99),
            (
                "asked again",
                vec![defaults(Some(60), None), defaults(Some(70), None)],
                0.7,
            ),
            (
                "asked no more",
                vec![defaults(Some(60), None), defaults(None, None)],
                DEFAULT_CHAT_SHARE,
            ),
            (
                "dragged before",
                vec![resize(0.3), defaults(Some(60), None)],
                0.3,
            ),
            (
                "dragged after",
                vec![defaults(Some(60), None), resize(0.3)],
                0.3,
            ),
        ];
        for (name, commands, share) in cases {
            assert_eq!(group_of(&page(commands)).chat_share(), share, "{name}");
        }
    }

    #[test]
    fn a_share_that_leaves_no_room_for_either_side_is_refused() {
        for percent in [0, 100, 255] {
            let mut layout = page(Vec::new());
            let before = layout.clone();
            let command = defaults(Some(percent), None);
            assert_eq!(layout.apply(command), Err(Error::PageShare(percent)));
            assert_eq!(layout, before, "{percent}: unchanged");
        }
    }

    #[test]
    fn a_narrow_page_puts_its_ide_where_it_asked_unless_one_was_dragged() {
        let below = || defaults(None, Some(Edge::Bottom));
        let place = Command::PlaceIde {
            pane: id("a"),
            edge: Edge::Left,
            view: EditorView::Open,
        };
        let cases = [
            ("narrow", vec![below()], 699.0, Edge::Bottom),
            ("wide", vec![below()], 700.0, Edge::Right),
            ("narrow and unasked", vec![], 699.0, Edge::Right),
            ("dragged", vec![below(), place], 699.0, Edge::Left),
        ];
        for (name, commands, width, edge) in cases {
            let area = sized(width);
            let layout = page(commands);
            let found = group_of(&layout).ide_edge_in(area, SidebarSide::Left);
            assert_eq!(found, edge, "{name}");
        }
    }

    #[test]
    fn what_a_page_asks_survives_the_stored_form() {
        let layout = page(vec![defaults(Some(60), Some(Edge::Bottom))]);
        let bytes = store(&layout, &[]).unwrap();
        assert_eq!(load(&bytes).unwrap().layout(), &layout, "round trip");
    }

    #[test]
    fn a_layout_stored_before_pages_could_ask_has_the_usual_ide() {
        let bytes = store(&page(Vec::new()), &[]).unwrap();
        let written = String::from_utf8(bytes).unwrap();
        for absent in ["pageShare", "narrowEdge"] {
            assert!(!written.contains(absent), "{written}");
        }
        let loaded = load(written.as_bytes()).unwrap();
        assert_eq!(group_of(loaded.layout()).chat_share(), DEFAULT_CHAT_SHARE);
    }

    #[test]
    fn a_stored_page_share_out_of_range_falls_back_to_the_default() {
        let layout = page(vec![defaults(Some(60), None)]);
        let written = String::from_utf8(store(&layout, &[]).unwrap()).unwrap();
        let broken = written.replace("\"pageShare\":0.6", "\"pageShare\":7");
        assert_ne!(broken, written, "{written}");
        let loaded = load(broken.as_bytes()).unwrap();
        assert_eq!(group_of(loaded.layout()).chat_share(), DEFAULT_CHAT_SHARE);
    }

    #[test]
    fn undo_keeps_what_the_page_asks_now() {
        let mut history = LayoutHistory::new(page(Vec::new()));
        history.apply(open(1, instance("t"))).unwrap();
        history
            .apply(defaults(Some(60), Some(Edge::Bottom)))
            .unwrap();
        assert!(history.undo(), "the tab");
        let group = group_of(history.layout());
        assert_eq!(group.chat_share(), 0.6, "share");
        let edge = group.ide_edge_in(sized(600.0), SidebarSide::Left);
        assert_eq!(edge, Edge::Bottom);
    }
}
